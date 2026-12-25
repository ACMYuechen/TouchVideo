package config

import "testing"

func TestAdminConfig(t *testing.T) {
	t.Setenv("MYSQL_PASSWORD", "db")
	t.Setenv("REDIS_PASSWORD", "cache")
	for raw, want := range map[string]int{"": 0, " 12, 99 ": 2, "1,,2": -1, "*": -1, "0": -1, "-9": -1} {
		t.Setenv("ADMIN_USER_IDS", raw)
		c, err := Load("../../etc/touchvideo-api.yaml")
		if (want < 0) != (err != nil) || (want >= 0 && len(c.AdminUserIDs) != want) {
			t.Errorf("bad admin configuration result for %q", raw)
		}
	}
}
