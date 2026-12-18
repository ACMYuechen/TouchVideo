package account

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"

	"github.com/redis/go-redis/v9"
)

type session struct {
	ID        uint64
	Version   uint64
	ExpiresAt int64
}

func (l *CommonLogic) sessionKey(token string) (string, error) {
	if len(token) != base64.RawURLEncoding.EncodedLen(32) {
		return "", accountmodel.ErrSession
	}
	if _, err := base64.RawURLEncoding.Strict().DecodeString(token); err != nil {
		return "", accountmodel.ErrSession
	}
	return "account:session:" + l.digest("session", token), nil
}

func (l *CommonLogic) Authenticate(ctx context.Context, token string) (accountmodel.Users, error) {
	key, err := l.sessionKey(token)
	if err != nil {
		return accountmodel.Users{}, err
	}
	data, err := l.cache.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return accountmodel.Users{}, accountmodel.ErrSession
	}
	if err != nil {
		return accountmodel.Users{}, accountmodel.ErrDependency
	}
	var record session
	if json.Unmarshal(data, &record) != nil || record.ID == 0 || record.ExpiresAt <= time.Now().Unix() {
		return accountmodel.Users{}, accountmodel.ErrSession
	}
	user, err := l.users.FindOne(ctx, record.ID)
	if err != nil {
		return accountmodel.Users{}, accountmodel.ErrDependency
	}
	if user == nil || user.AuthVersion != record.Version || user.Status != "active" {
		return accountmodel.Users{}, accountmodel.ErrSession
	}
	return *user, nil
}
