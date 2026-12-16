package config

import (
	"strings"
	"testing"
)

func TestLoadValidatesEnvironment(t *testing.T) {
	t.Setenv("MYSQL_ADDR", "mysql:3306")
	t.Setenv("MYSQL_USER", "test_user")
	t.Setenv("MYSQL_DATABASE", "test_db")
	t.Setenv("MYSQL_PASSWORD", "test-secret-never-log")
	t.Setenv("REDIS_ADDR", "redis:6379")
	t.Setenv("REDIS_PASSWORD", "test-redis-secret")
	c, err := Load("../../etc/touchvideo-api.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if c.MySQL.User != "test_user" || c.MySQL.Database != "test_db" || c.MySQL.Password != "test-secret-never-log" {
		t.Fatal("environment overrides were not applied")
	}
	c.MySQL.MaxIdleConns = c.MySQL.MaxOpenConns + 1
	if err := c.validate(); err == nil {
		t.Fatal("invalid pool limits were accepted")
	}
	t.Setenv("MYSQL_PASSWORD", "")
	_, err = Load("../../etc/touchvideo-api.yaml")
	if err == nil || !strings.Contains(err.Error(), "MYSQL_PASSWORD") {
		t.Fatalf("missing credential must name the missing setting, got %v", err)
	}
	if strings.Contains(err.Error(), "test-secret-never-log") {
		t.Fatal("configuration error disclosed a credential")
	}
}
