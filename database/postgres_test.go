package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfig_DSN(t *testing.T) {
	cfg := Config{
		Host:     "db.example.com",
		Port:     5432,
		User:     "app",
		Password: "pass",
		DBName:   "mydb",
		SSLMode:  "require",
	}
	expected := "host=db.example.com port=5432 user=app password=pass dbname=mydb sslmode=require"
	assert.Equal(t, expected, cfg.DSN())
}

func TestConfig_DatabaseURL(t *testing.T) {
	cfg := Config{
		Host:     "localhost",
		Port:     5432,
		User:     "admin",
		Password: "secret",
		DBName:   "testdb",
		SSLMode:  "disable",
	}
	expected := "postgres://admin:secret@localhost:5432/testdb?sslmode=disable"
	assert.Equal(t, expected, cfg.DatabaseURL())
}
