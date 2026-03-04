package config

import (
	"testing"
)

func TestLoad_UsesDefaultsWhenEnvMissing(t *testing.T) {
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")
	t.Setenv("DB_SSLMODE", "")

	cfg := Load()

	if cfg.DB.Host != "localhost" {
		t.Fatalf("expected default host localhost, got %s", cfg.DB.Host)
	}
	if cfg.DB.Port != "5432" {
		t.Fatalf("expected default port 5432, got %s", cfg.DB.Port)
	}
	if cfg.DB.User != "andriipuziuk" {
		t.Fatalf("expected default user andriipuziuk, got %s", cfg.DB.User)
	}
	if cfg.DB.Password != "postgres" {
		t.Fatalf("expected default password postgres, got %s", cfg.DB.Password)
	}
	if cfg.DB.Name != "postgres" {
		t.Fatalf("expected default db name postgres, got %s", cfg.DB.Name)
	}
	if cfg.DB.SSLMode != "disable" {
		t.Fatalf("expected default sslmode disable, got %s", cfg.DB.SSLMode)
	}
}

func TestLoad_UsesEnvironmentOverrides(t *testing.T) {
	t.Setenv("DB_HOST", "db.example.local")
	t.Setenv("DB_PORT", "6432")
	t.Setenv("DB_USER", "app_user")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_NAME", "habit_app")
	t.Setenv("DB_SSLMODE", "require")

	cfg := Load()

	if cfg.DB.Host != "db.example.local" {
		t.Fatalf("expected host override, got %s", cfg.DB.Host)
	}
	if cfg.DB.Port != "6432" {
		t.Fatalf("expected port override, got %s", cfg.DB.Port)
	}
	if cfg.DB.User != "app_user" {
		t.Fatalf("expected user override, got %s", cfg.DB.User)
	}
	if cfg.DB.Password != "secret" {
		t.Fatalf("expected password override, got %s", cfg.DB.Password)
	}
	if cfg.DB.Name != "habit_app" {
		t.Fatalf("expected db name override, got %s", cfg.DB.Name)
	}
	if cfg.DB.SSLMode != "require" {
		t.Fatalf("expected sslmode override, got %s", cfg.DB.SSLMode)
	}
}

func TestDBConfig_DSN(t *testing.T) {
	dbCfg := DBConfig{
		Host:     "localhost",
		User:     "postgres",
		Password: "postgres",
		Name:     "b_habit",
		Port:     "5432",
		SSLMode:  "disable",
	}

	dsn := dbCfg.DSN()
	expected := "host=localhost user=postgres password=postgres dbname=b_habit port=5432 sslmode=disable"
	if dsn != expected {
		t.Fatalf("expected DSN %q, got %q", expected, dsn)
	}
}
