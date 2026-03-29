package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testConfig struct {
	Server struct {
		Host string `mapstructure:"host"`
		Port int    `mapstructure:"port"`
	} `mapstructure:"server"`
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	cfgFile := filepath.Join(dir, "config.yaml")
	err := os.WriteFile(cfgFile, []byte("server:\n  host: localhost\n  port: 8080\n"), 0600)
	require.NoError(t, err)

	var cfg testConfig
	err = Load(cfgFile, "TEST_APP", &cfg)
	require.NoError(t, err)
	assert.Equal(t, "localhost", cfg.Server.Host)
	assert.Equal(t, 8080, cfg.Server.Port)
}

func TestLoad_EnvOverride(t *testing.T) {
	dir := t.TempDir()
	cfgFile := filepath.Join(dir, "config.yaml")
	err := os.WriteFile(cfgFile, []byte("server:\n  host: localhost\n  port: 8080\n"), 0600)
	require.NoError(t, err)

	t.Setenv("MYAPP_SERVER_HOST", "0.0.0.0")

	var cfg testConfig
	err = Load(cfgFile, "MYAPP", &cfg)
	require.NoError(t, err)
	assert.Equal(t, "0.0.0.0", cfg.Server.Host)
}

func TestLoad_FileNotFound(t *testing.T) {
	var cfg testConfig
	err := Load("/nonexistent/config.yaml", "TEST", &cfg)
	assert.Error(t, err)
}
