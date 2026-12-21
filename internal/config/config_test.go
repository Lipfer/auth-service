package config

import (
	"testing"
)

func TestLoadDefaultPort(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DB_NAME", "test_db_name")
	t.Setenv("DB_USER", "test_username")
	t.Setenv("DB_PASSWORD", "test_password")
	t.Setenv("DB_HOST", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load configuration: %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Expected default port 8080, got %s", cfg.Port)
	}
	if cfg.DBName != "test_db_name" {
		t.Errorf("Expected DBName test_db_name, got %s", cfg.DBName)
	}
	if cfg.DBUser != "test_username" {
		t.Errorf("Expected DBUser test_username, got %s", cfg.DBUser)
	}
	if cfg.DBPassword != "test_password" {
		t.Errorf("Expected DBPassword test_password, got %s", cfg.DBPassword)
	}
	if cfg.DBHost != "127.0.0.1" {
		t.Errorf("Expected default DBHost to be 127.0.0.1, got %s", cfg.DBHost)
	}
}
func TestLoadCustomPort(t *testing.T) {
	t.Setenv("PORT", "9000")
	t.Setenv("DB_NAME", "test_db_name")
	t.Setenv("DB_USER", "test_username")
	t.Setenv("DB_PASSWORD", "test_password")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load configuration: %v", err)
	}
	if cfg.Port != "9000" {
		t.Errorf("Expected port 9000, got %s", cfg.Port)
	}
}

func TestLoadMissingDBName(t *testing.T) {
	t.Setenv("DB_NAME", "")
	t.Setenv("DB_USER", "test_username")
	t.Setenv("DB_PASSWORD", "test_password")
	_, err := Load()
	if err == nil || err.Error() != "DB_NAME is required" {
		t.Errorf("Expected error for missing DB_NAME, got %v", err)
	}
}

func TestLoadMissingDBUser(t *testing.T) {
	t.Setenv("DB_NAME", "test_db_name")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "test_password")
	_, err := Load()
	if err == nil || err.Error() != "DB_USER is required" {
		t.Errorf("Expected error for missing DB_USER, got %v", err)
	}
}

func TestLoadMissingDBPassword(t *testing.T) {
	t.Setenv("DB_NAME", "test_db_name")
	t.Setenv("DB_USER", "test_username")
	t.Setenv("DB_PASSWORD", "")
	_, err := Load()
	if err == nil || err.Error() != "DB_PASSWORD is required" {
		t.Errorf("Expected error for missing DB_PASSWORD, got %v", err)
	}
}

func TestDSN(t *testing.T) {
	cfg := Config{
		DBName:     "test_db_name",
		DBUser:     "test_username",
		DBPassword: "test_password",
		DBHost:     "127.0.0.1",
		DBPort:     "5432",
	}
	dsn := cfg.DSN()
	expected := "postgres://test_username:test_password@127.0.0.1:5432/test_db_name"
	if dsn != expected {
		t.Errorf("Expected DSN %s, got %s", expected, dsn)
	}
}

func TestDSNWithSpecialCharacters(t *testing.T) {
	cfg := Config{
		DBName:     "test_db_name",
		DBUser:     "test_user",
		DBPassword: "p@ssw0rd!$",
		DBHost:     "MyHost",
		DBPort:     "5432",
	}
	dsn := cfg.DSN()
	expected := "postgres://test_user:p%40ssw0rd%21$@MyHost:5432/test_db_name"
	if dsn != expected {
		t.Errorf("Expected DSN %s, got %s", expected, dsn)
	}
}
