package cliutils

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/kunalvirwal/shogun-cd/cli/client"
	"github.com/kunalvirwal/shogun-cd/cli/config"
)

type Factory struct {
	Server string
	Http   *http.Client
	config *config.Config
}

func NewFactory(httpClient *http.Client) *Factory {
	return &Factory{
		Http: httpClient,
	}
}

func (f *Factory) LoadConfig() (*config.Config, error) {
	if f.config == nil {
		cfg, err := config.Load()
		if err != nil {
			return nil, err
		}
		f.config = cfg
	}
	return f.config, nil
}

func (f *Factory) SaveConfig(cfg *config.Config) error {
	if err := config.Save(cfg); err != nil {
		return err
	}
	f.config = cfg
	return nil
}

func (f *Factory) GetServer() string {
	if f.Server != "" {
		return f.Server
	}

	if env := os.Getenv("SHOGUN_SERVER"); env != "" {
		return env
	}

	if cfg, err := f.LoadConfig(); err == nil && cfg.Server != "" {
		return cfg.Server
	}

	return ""
}

func (f *Factory) getCredentials() string {
	if env := os.Getenv("SHOGUN_API_KEY"); env != "" {
		return env
	}

	if cfg, err := f.LoadConfig(); err == nil && cfg.APIKey != "" {
		return cfg.APIKey
	}
	return ""
}

func (f *Factory) GetEmail() string {
	if cfg, err := f.LoadConfig(); err == nil && cfg.Email != "" {
		return cfg.Email
	}
	return ""
}

func (f *Factory) NewClient() (*client.Client, error) {
	server := f.GetServer()
	if server == "" {
		return nil, fmt.Errorf("no server set: use --server or SHOGUN_SERVER")
	}
	if strings.HasPrefix(server, "http://") {
		fmt.Fprintln(os.Stderr, "Warning! Connecting over http, your API key is sent unencrypted. Using https:// is advised")
		fmt.Println()
	}
	return client.NewClient(server, f.getCredentials(), f.Http), nil
}
