// Code scaffolded by goctl. Only init once, Safe to edit.

package account

import (
	"context"
	"errors"
	"time"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

type UsersModel interface {
	usersModel
	FindOrCreateByEmail(ctx context.Context, email string, verifiedAt time.Time) (*Users, error)
	UpdatePassword(ctx context.Context, id, expectedVersion uint64, hash string) (bool, error)
	SelectSchool(ctx context.Context, user Users, schoolID string) (bool, error)
}

type customUsersModel struct {
	*defaultUsersModel
}

func NewUsersModel(conn *gorm.DB) UsersModel {
	return &customUsersModel{defaultUsersModel: newUsersModel(conn)}
}

func (m *customUsersModel) FindOrCreateByEmail(ctx context.Context, email string, verifiedAt time.Time) (*Users, error) {
	user, err := m.FindByEmail(ctx, email)
	if err != nil || user != nil {
		return user, err
	}
	user = &Users{Email: email, EmailVerifiedAt: verifiedAt}
	err = m.InsertOne(ctx, user)
	if err == nil {
		return user, nil
	}
	// A concurrent registration won the unique index. Keep its credentials and status.
	var conflict *mysql.MySQLError
	if errors.As(err, &conflict) && conflict.Number == 1062 {
		return m.FindByEmail(ctx, email)
	}
	return nil, err
}

// UpdatePassword also revokes previous sessions. A stale or disabled account cannot be changed.
func (m *customUsersModel) UpdatePassword(ctx context.Context, id, expectedVersion uint64, hash string) (bool, error) {
	result := m.conn.WithContext(ctx).Model(&Users{}).
		Where("id = ? AND auth_version = ? AND status = ?", id, expectedVersion, "active").
		Updates(map[string]any{"password_hash": hash, "auth_version": gorm.Expr("auth_version + 1")})
	return result.RowsAffected == 1, result.Error
}

// MySQL's null-safe equality covers both first selection and replacing a disabled school.
func (m *customUsersModel) SelectSchool(ctx context.Context, user Users, schoolID string) (bool, error) {
	result := m.conn.WithContext(ctx).Model(&Users{}).
		Where("id = ? AND auth_version = ? AND status = ? AND school_id <=> ?", user.ID, user.AuthVersion, "active", user.SchoolID).
		Update("school_id", schoolID)
	return result.RowsAffected == 1, result.Error
}
