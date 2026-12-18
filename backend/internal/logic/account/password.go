package account

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"strings"

	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"

	"golang.org/x/crypto/argon2"
)

// Only accept the parameters we issue. Never allocate memory based on a
// work factor read from the database.
const hashPrefix = "$argon2id$v=19$m=19456,t=2,p=1$"

func (l *CommonLogic) derive(ctx context.Context, password string, salt []byte) ([]byte, error) {
	select {
	case l.hashSlots <- struct{}{}:
		defer func() { <-l.hashSlots }()
	case <-ctx.Done():
		return nil, accountmodel.ErrDependency
	}
	return argon2.IDKey([]byte(password), salt, 2, 19456, 1, 32), nil
}

func (l *CommonLogic) hashPassword(ctx context.Context, password string) (string, error) {
	salt := make([]byte, 16)
	rand.Read(salt)
	key, err := l.derive(ctx, password, salt)
	if err != nil {
		return "", err
	}
	return hashPrefix + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key), nil
}

func (l *CommonLogic) verifyPassword(ctx context.Context, hash *string, password string) (bool, error) {
	// Unknown users and accounts without passwords still pay for one Argon2 run.
	var salt, expected []byte
	if hash != nil && strings.HasPrefix(*hash, hashPrefix) {
		a, b, _ := strings.Cut(strings.TrimPrefix(*hash, hashPrefix), "$")
		salt, _ = base64.RawStdEncoding.Strict().DecodeString(a)
		expected, _ = base64.RawStdEncoding.Strict().DecodeString(b)
	}
	valid := len(salt) == 16 && len(expected) == 32
	if !valid {
		salt, expected = make([]byte, 16), make([]byte, 32)
	}
	actual, err := l.derive(ctx, password, salt)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(expected, actual) == 1 && valid, nil
}
