package config

import (
	"os"
	"path"
	"regexp"

	"github.com/crazy-max/diun/v4/internal/model"
	"github.com/crazy-max/gonfig"
	"github.com/go-playground/validator/v10"
	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
)

var metricsMetadataKeyRegexp = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// Config holds configuration details
type Config struct {
	Db        *model.Db        `yaml:"db,omitempty" json:"db,omitempty"`
	Watch     *model.Watch     `yaml:"watch,omitempty" json:"watch,omitempty"`
	Defaults  *model.Defaults  `yaml:"defaults,omitempty" json:"defaults,omitempty"`
	Metrics   *model.Metrics   `yaml:"metrics,omitempty" json:"metrics,omitempty"`
	Notif     *model.Notif     `yaml:"notif,omitempty" json:"notif,omitempty"`
	RegOpts   model.RegOpts    `yaml:"regopts,omitempty" json:"regopts,omitempty" validate:"unique=Name,dive"`
	Providers *model.Providers `yaml:"providers,omitempty" json:"providers,omitempty"`
}

// Load returns Config struct
func Load(config string) (*Config, error) {
	cfg := Config{
		Db:       (&model.Db{}).GetDefaults(),
		Watch:    (&model.Watch{}).GetDefaults(),
		Defaults: (&model.Defaults{}).GetDefaults(),
		Metrics:  (&model.Metrics{}).GetDefaults(),
	}

	fileLoader := gonfig.NewFileLoader(gonfig.FileLoaderConfig{
		Filename: config,
		Finder: gonfig.Finder{
			BasePaths:  []string{"/etc/diun/diun", "$XDG_CONFIG_HOME/diun", "$HOME/.config/diun", "./diun"},
			Extensions: []string{"yaml", "yml"},
		},
	})
	if found, err := fileLoader.Load(&cfg); err != nil {
		return nil, errors.Wrap(err, "failed to decode configuration from file")
	} else if !found {
		log.Debug().Msg("No configuration file found")
	} else {
		log.Info().Msgf("Configuration loaded from file: %s", fileLoader.GetFilename())
	}

	envLoader := gonfig.NewEnvLoader(gonfig.EnvLoaderConfig{
		Prefix: "DIUN_",
	})
	if found, err := envLoader.Load(&cfg); err != nil {
		return nil, errors.Wrap(err, "failed to decode configuration from environment variables")
	} else if !found {
		log.Debug().Msg("No DIUN_* environment variables defined")
	} else {
		log.Info().Msgf("Configuration loaded from %d environment variable(s)", len(envLoader.GetVars()))
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	for _, reg := range cfg.RegOpts {
		switch {
		case reg.Username != "" || reg.UsernameFile != "":
			log.Warn().Str("regopt", reg.Name).Msg("top-level registry credentials are deprecated; use auth.static instead")
		case reg.Password != "" || reg.PasswordFile != "":
			log.Warn().Str("regopt", reg.Name).Msg("top-level registry password fields are unused without a username; remove them and leave auth unset to keep using Docker credentials")
		}
	}
	if cfg.Defaults != nil && cfg.Defaults.WatchRepo != nil {
		log.Warn().Msg("defaults.watchRepo / DIUN_DEFAULTS_WATCHREPO is deprecated; use defaults.watchMode / DIUN_DEFAULTS_WATCHMODE (true: all, false: tag)")
	}

	return new(cfg), nil
}

func (cfg *Config) validate() error {
	if len(cfg.Db.Path) > 0 {
		if err := os.MkdirAll(path.Dir(cfg.Db.Path), os.ModePerm); err != nil {
			return errors.Wrap(err, "cannot create database destination folder")
		}
	}
	if cfg.Watch.Healthchecks != nil && len(cfg.Watch.Healthchecks.UUID) == 0 && len(cfg.Watch.Healthchecks.UUIDFile) == 0 {
		return errors.New("healthchecks UUID is required")
	}
	if cfg.Providers == nil {
		return errors.New("at least one provider is required")
	}
	for _, key := range cfg.Metrics.MetadataLabels {
		if !metricsMetadataKeyRegexp.MatchString(key) {
			return errors.Errorf("invalid metrics metadata label key %q: only letters, digits, and underscores are allowed", key)
		}
	}
	return validator.New().Struct(cfg)
}
