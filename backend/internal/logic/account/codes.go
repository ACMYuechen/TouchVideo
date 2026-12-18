package account

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"

	"github.com/redis/go-redis/v9"
)

func (l *CommonLogic) digest(parts ...string) string {
	mac := hmac.New(sha256.New, l.key)
	mac.Write([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(mac.Sum(nil))
}

// Check every window before incrementing any of them. A rejected request
// neither spends another quota nor extends the existing window.
var takeQuota = redis.NewScript(`
for i,key in ipairs(KEYS) do
  if tonumber(redis.call('GET',key) or '0') >= tonumber(ARGV[2*i-1]) then return 0 end
end
for i,key in ipairs(KEYS) do
  if redis.call('INCR',key)==1 then redis.call('PEXPIRE',key,ARGV[2*i]) end
end
return 1
`)

type quota struct {
	key    string
	max    int
	window time.Duration
}

func (l *CommonLogic) limit(ctx context.Context, quotas ...quota) error {
	keys := make([]string, 0, len(quotas))
	args := make([]any, 0, 2*len(quotas))
	for _, q := range quotas {
		keys = append(keys, "account:limit:"+q.key)
		args = append(args, q.max, q.window.Milliseconds())
	}
	ok, err := takeQuota.Run(ctx, l.cache, keys, args...).Int()
	if err != nil {
		return accountmodel.ErrDependency
	}
	if ok != 1 {
		return accountmodel.ErrRate
	}
	return nil
}

func (l *CommonLogic) limitAttempts(ctx context.Context, kind, email, ip string) error {
	return l.limit(ctx,
		quota{kind + ":email:" + l.digest(email), l.policy.AttemptsPerEmail10Min, 10 * time.Minute},
		quota{kind + ":ip:" + l.digest(ip), l.policy.AttemptsPerIP10Min, 10 * time.Minute})
}

func (l *CommonLogic) codeKey(email, purpose string) string {
	return "account:code:" + purpose + ":" + l.digest(email)
}

// Compare, increment failures and delete on success/exhaustion atomically.
// The HMAC binds the code to both the normalized address and the purpose.
var consumeCode = redis.NewScript(`
local digest=redis.call('HGET',KEYS[1],'digest')
if not digest then return 0 end
if digest==ARGV[1] then
  redis.call('DEL',KEYS[1])
  return 1
end
if redis.call('HINCRBY',KEYS[1],'failures',1)>=tonumber(ARGV[2]) then
  redis.call('DEL',KEYS[1])
end
return 0
`)

func (l *CommonLogic) consume(ctx context.Context, email, purpose, code, ip string) error {
	if err := l.limitAttempts(ctx, "verify", email, ip); err != nil {
		return err
	}
	if !validCode(code) {
		return accountmodel.ErrCode
	}
	key := l.codeKey(email, purpose)
	ok, err := consumeCode.Run(ctx, l.cache, []string{key}, l.digest(key, code), l.policy.CodeAttempts).Int()
	if err != nil {
		return accountmodel.ErrDependency
	}
	if ok != 1 {
		return accountmodel.ErrCode
	}
	return nil
}
