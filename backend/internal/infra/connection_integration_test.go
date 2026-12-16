//go:build integration

package infra

import (
	"os"
	"strings"
	"testing"

	"github.com/ACMYuechen/TouchVideo/backend/internal/config"
)

func TestInvalidCredentialsFailWithoutDisclosure(t *testing.T) {
	if os.Getenv("TOUCHVIDEO_TEST_ENV") != "1" {
		t.Fatal("run integration tests through make test")
	}
	c, err := config.Load(os.Getenv("TOUCHVIDEO_CONFIG"))
	if err != nil {
		t.Fatal(err)
	}
	const secret = "deliberately-invalid-test-secret"
	c.MySQL.Password = secret
	if db, err := NewMySQL(c.MySQL); err == nil {
		pool, _ := db.DB()
		pool.Close()
		t.Fatal("invalid MySQL password was accepted")
	} else if strings.Contains(err.Error(), secret) {
		t.Fatal("MySQL error exposed credentials")
	}
	c.Redis.Password = secret
	if client, err := NewRedis(c.Redis); err == nil {
		client.Close()
		t.Fatal("invalid Redis password was accepted")
	} else if strings.Contains(err.Error(), secret) {
		t.Fatal("Redis error exposed credentials")
	}
}
