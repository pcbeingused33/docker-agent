package v9

import (
	"github.com/goccy/go-yaml"

	"github.com/docker/docker-agent/pkg/config/types"
	previous "github.com/docker/docker-agent/pkg/config/v8"
)

func Register(parsers map[string]func([]byte) (any, error), upgraders *[]func(any, []byte) (any, error)) {
	parsers[Version] = func(d []byte) (any, error) { return parse(d) }
	*upgraders = append(*upgraders, upgradeIfNeeded)
}

func parse(data []byte) (Config, error) {
	var cfg Config
	err := yaml.UnmarshalWithOptions(data, &cfg, yaml.Strict())
	return cfg, err
}

func upgradeIfNeeded(c any, raw []byte) (any, error) {
	old, ok := c.(previous.Config)
	if !ok {
		return c, nil
	}

	var config Config
	types.CloneThroughJSON(old, &config)

	// v8's redact_secrets is a plain bool with omitempty, so an explicit
	// false doesn't survive the clone and would read as unset (on) here.
	var original struct {
		Agents map[string]struct {
			RedactSecrets *bool `yaml:"redact_secrets"`
		} `yaml:"agents"`
	}
	if err := yaml.Unmarshal(raw, &original); err != nil {
		return nil, err
	}
	for i := range config.Agents {
		config.Agents[i].RedactSecrets = original.Agents[config.Agents[i].Name].RedactSecrets
	}

	return config, nil
}
