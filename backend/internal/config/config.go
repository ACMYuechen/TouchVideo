package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	AdminUserIDs     []uint64 `json:",optional"`
	UploadDir        string   `json:",default=videos"`
	MySQL            MySQLConfig
	Redis            RedisConfig
	Auth             AuthConfig
	Mail             MailConfig
	Schools          []SchoolConfig `json:",optional"`
	ReadinessTimeout time.Duration  `json:",default=2s"`
}

type MySQLConfig struct {
	AutoMigrate     bool `json:",default=false"`
	Addr            string
	Database        string
	User            string
	Password        string        `json:",optional"`
	MaxOpenConns    int           `json:",default=10"`
	MaxIdleConns    int           `json:",default=5"`
	ConnMaxLifetime time.Duration `json:",default=5m"`
	Timeout         time.Duration `json:",default=5s"`
}

type RedisConfig struct {
	Addr     string
	Password string        `json:",optional"`
	DB       int           `json:",default=0"`
	Timeout  time.Duration `json:",default=2s"`
}

// Load keeps secret values out of YAML and never includes their contents in errors.
func Load(path string) (Config, error) {
	var c Config
	if err := conf.Load(path, &c); err != nil {
		return c, fmt.Errorf("load config: %w", err)
	}
	for name, target := range map[string]*string{
		"MYSQL_ADDR": &c.MySQL.Addr, "MYSQL_DATABASE": &c.MySQL.Database,
		"MYSQL_USER": &c.MySQL.User, "MYSQL_PASSWORD": &c.MySQL.Password,
		"REDIS_ADDR": &c.Redis.Addr, "REDIS_PASSWORD": &c.Redis.Password,
		"AUTH_SECRET": &c.Auth.Secret, "EMAIL_MODE": &c.Mail.Mode,
		"EMAIL_SMTP_ADDR": &c.Mail.Addr, "EMAIL_FROM": &c.Mail.From, "EMAIL_PASSWORD": &c.Mail.Password,
	} {
		if value, ok := os.LookupEnv(name); ok {
			*target = value
		}
	}
	if raw, ok := os.LookupEnv("ADMIN_USER_IDS"); ok {
		c.AdminUserIDs = nil
		if strings.TrimSpace(raw) != "" {
			for _, part := range strings.Split(raw, ",") {
				id, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64)
				if err != nil || id == 0 {
					return c, fmt.Errorf("ADMIN_USER_IDS must contain positive user IDs")
				}
				c.AdminUserIDs = append(c.AdminUserIDs, id)
			}
		}
	}
	// The default HTTP logger can dump headers and bodies on 5xx responses.
	c.Middlewares.Log = false
	return c, c.validate()
}

// Keep this separate from go-zero's Validate hook: credentials are injected
// after the YAML loader returns, so runtime validation must happen here.
func (c Config) validate() error {
	for _, field := range []struct{ name, value string }{
		{"MYSQL_DATABASE", c.MySQL.Database}, {"MYSQL_USER", c.MySQL.User},
		{"MYSQL_PASSWORD", c.MySQL.Password}, {"REDIS_PASSWORD", c.Redis.Password},
	} {
		if strings.TrimSpace(field.value) == "" {
			return fmt.Errorf("%s is required", field.name)
		}
	}
	for _, addr := range []struct{ name, value string }{
		{"MYSQL_ADDR", c.MySQL.Addr}, {"REDIS_ADDR", c.Redis.Addr},
	} {
		if _, _, err := net.SplitHostPort(addr.value); err != nil {
			return fmt.Errorf("%s must use host:port", addr.name)
		}
	}
	if c.MySQL.MaxOpenConns <= 0 || c.MySQL.MaxIdleConns < 0 || c.MySQL.MaxIdleConns > c.MySQL.MaxOpenConns {
		return fmt.Errorf("MySQL connection pool limits are invalid")
	}
	if c.MySQL.Timeout <= 0 || c.Redis.Timeout <= 0 || c.ReadinessTimeout <= 0 || c.MySQL.ConnMaxLifetime <= 0 {
		return fmt.Errorf("dependency timeouts and connection lifetime must be positive")
	}
	if c.Redis.DB < 0 {
		return fmt.Errorf("Redis DB must be non-negative")
	}
	return nil
}
