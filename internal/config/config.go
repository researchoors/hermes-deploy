package config

import (
	"encoding/json"
	"errors"
)

type Config struct {
	WebhookSecretFile string                `json:"webhook_secret_file"`
	AllowedRepos      []string              `json:"allowed_repos"`
	Controllers       map[string]Controller `json:"controllers"`
}

type Controller struct {
	Addr      string `json:"addr"`
	TokenFile string `json:"token_file"`
}

func Parse(data []byte) (Config, error) {
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	if len(cfg.AllowedRepos) == 0 {
		return Config{}, errors.New("config missing allowed_repos")
	}
	if len(cfg.Controllers) == 0 {
		return Config{}, errors.New("config missing controllers")
	}
	for name, controller := range cfg.Controllers {
		if name == "" || controller.Addr == "" {
			return Config{}, errors.New("config contains controller without name or addr")
		}
	}
	return cfg, nil
}

func (c Config) RepoAllowed(repo string) bool {
	for _, allowed := range c.AllowedRepos {
		if allowed == repo {
			return true
		}
	}
	return false
}

func (c Config) Controller(name string) (Controller, bool) {
	controller, ok := c.Controllers[name]
	return controller, ok
}
