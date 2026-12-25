package account

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"slices"
	"strconv"
	"time"

	"github.com/ACMYuechen/TouchVideo/backend/internal/config"
	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/redis/go-redis/v9"
)

type Sender interface {
	SendCode(ctx context.Context, email, purpose, code string, ttl time.Duration) error
}

// CommonLogic is shared by account handlers. Request state belongs to the individual logic.
type CommonLogic struct {
	users     accountmodel.UsersModel
	cache     *redis.Client
	sender    Sender
	policy    config.AuthConfig
	key       []byte
	hashSlots chan struct{}
	schools   []types.School
	admins    []uint64
}

func NewCommonLogic(users accountmodel.UsersModel, cache *redis.Client, sender Sender, c config.Config) (*CommonLogic, error) {
	if err := c.ValidateAccount(); err != nil {
		return nil, err
	}
	key, _ := base64.StdEncoding.DecodeString(c.Auth.Secret)
	schools := make([]types.School, 0, len(c.Schools))
	for _, school := range c.Schools {
		if school.Enabled {
			schools = append(schools, types.School{ID: school.ID, Name: school.Name})
		}
	}
	return &CommonLogic{
		schools:   schools,
		admins:    c.AdminUserIDs,
		users:     users,
		cache:     cache,
		sender:    sender,
		policy:    c.Auth,
		key:       key,
		hashSlots: make(chan struct{}, c.Auth.HashConcurrency),
	}, nil
}

// Both login methods issue a session for the exact account version they verified.
func (l *CommonLogic) finishLogin(ctx context.Context, user accountmodel.Users) (*types.LoginResponse, error) {
	if user.Status != "active" {
		return nil, accountmodel.ErrDisabled
	}
	raw := make([]byte, 32)
	rand.Read(raw)
	token := base64.RawURLEncoding.EncodeToString(raw)
	key, err := l.sessionKey(token)
	if err != nil {
		return nil, err
	}
	expiry := time.Now().Add(l.policy.SessionTTL).Unix()
	data, err := json.Marshal(session{ID: user.ID, Version: user.AuthVersion, ExpiresAt: expiry})
	if err != nil {
		return nil, accountmodel.ErrDependency
	}
	if err := l.cache.Set(ctx, key, data, l.policy.SessionTTL).Err(); err != nil {
		return nil, accountmodel.ErrDependency
	}
	return &types.LoginResponse{
		Code: "OK", Message: "ok", RequestID: middleware.RequestIDFrom(ctx),
		Data: types.LoginData{User: l.currentUser(user), Token: token, ExpiresAt: expiry},
	}, nil
}

func (l *CommonLogic) changePassword(ctx context.Context, user accountmodel.Users, purpose, code, password, ip string) error {
	if err := l.checkPassword(password); err != nil {
		return err
	}
	if err := l.consume(ctx, user.Email, purpose, code, ip); err != nil {
		return err
	}
	if user.ID == 0 {
		return accountmodel.ErrCode
	}
	if user.Status != "active" {
		return accountmodel.ErrDisabled
	}
	hash, err := l.hashPassword(ctx, password)
	if err != nil {
		return err
	}
	updated, err := l.users.UpdatePassword(ctx, user.ID, user.AuthVersion, hash)
	if err != nil {
		return accountmodel.ErrDependency
	}
	if !updated {
		return accountmodel.ErrChanged
	}
	return nil
}

func (l *CommonLogic) school(id string) *types.School {
	for _, s := range l.schools {
		if s.ID == id {
			return &s
		}
	}
	return nil
}

func (l *CommonLogic) currentUser(user accountmodel.Users) types.CurrentUser {
	current := types.CurrentUser{ID: strconv.FormatUint(user.ID, 10), Email: user.Email, HasPassword: user.PasswordHash != nil}
	if user.SchoolID != nil {
		current.School = l.school(*user.SchoolID)
		current.SchoolUnavailable = current.School == nil
	}
	return current
}

func (l *CommonLogic) userResponse(ctx context.Context, user accountmodel.Users) *types.UserResponse {
	return &types.UserResponse{Code: "OK", Message: "ok", Data: l.currentUser(user), RequestID: middleware.RequestIDFrom(ctx)}
}

func emptyResponse(ctx context.Context, err error) (*types.EmptyResponse, error) {
	if err != nil {
		return nil, err
	}
	return &types.EmptyResponse{Code: "OK", Message: "ok", RequestID: middleware.RequestIDFrom(ctx)}, nil
}

// HasSchool checks the live account against the enabled school catalogue.
func (l *CommonLogic) HasSchool(user accountmodel.Users, id string) bool {
	return user.SchoolID != nil && *user.SchoolID == id && l.school(id) != nil
}

func (l *CommonLogic) IsAdmin(id uint64) bool {
	return id != 0 && slices.Contains(l.admins, id)
}

// SchoolName returns an empty string when a school is no longer available.
func (l *CommonLogic) SchoolName(id string) string {
	if s := l.school(id); s != nil {
		return s.Name
	}
	return ""
}
