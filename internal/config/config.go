package config

import (
	"errors"
	"net"
	"net/url"
	"os"
)

type Config struct {
	Port       string
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
}

func Load() (Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "127.0.0.1"
	}
	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		return Config{}, errors.New("DB_NAME is required")
	}
	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		return Config{}, errors.New("DB_USER is required")
	}
	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		return Config{}, errors.New("DB_PASSWORD is required")
	}
	return Config{
		Port:       port,
		DBHost:     dbHost,
		DBPort:     dbPort,
		DBName:     dbName,
		DBUser:     dbUser,
		DBPassword: dbPassword,
	}, nil
}

func (c Config) DSN() string {
	u := url.URL{
		Scheme: "postgres",
		Path:   "/" + c.DBName,
		Host:   net.JoinHostPort(c.DBHost, c.DBPort),
		User:   url.UserPassword(c.DBUser, c.DBPassword),
	}
	return u.String()
}
