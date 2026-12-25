package initiator

import (
	"fmt"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type Config struct {
	Names  []string
	Path   string
	Type   string
	Logger *zap.Logger
}
type JWTConfig struct {
	Issuer     string        `mapstructure:"issuer"`
	AccessTTL  time.Duration `mapstructure:"access_ttl"`
	RefreshTTL time.Duration `mapstructure:"refresh_ttl"`
	Secrets    []string      `mapstructure:"secrets"`
}

func LoadJWTConfig() (JWTConfig, error) {
	config := JWTConfig{
		Issuer:     viper.GetString("jwt.issuer"),
		AccessTTL:  viper.GetDuration("jwt.access_ttl"),
		RefreshTTL: viper.GetDuration("jwt.refresh_ttl"),
		Secrets:    viper.GetStringSlice("jwt.secrets"),
	}

	if strings.TrimSpace(config.Issuer) == "" {
		return JWTConfig{}, fmt.Errorf("jwt.issuer is required")
	}
	if config.AccessTTL <= 0 {
		return JWTConfig{}, fmt.Errorf("jwt.access_ttl must be positive")
	}
	if len(config.Secrets) == 0 {
		return JWTConfig{}, fmt.Errorf("jwt.secrets must contain at least one key")
	}
	if config.RefreshTTL <= 0 {
		return JWTConfig{}, fmt.Errorf("jwt.refresh_ttl must be positive")
	}
	for i, secret := range config.Secrets {
		if len(secret) < 32 {
			return JWTConfig{}, fmt.Errorf("jwt.secrets[%d] must be at least 32 bytes", i)
		}
	}

	return config, nil
}

func InitConfig(config Config) error {
	if config.Logger == nil {
		return fmt.Errorf("logger cannot be nil")
	}

	if len(config.Names) == 0 || config.Path == "" {
		return fmt.Errorf("config names and path cannot be empty")
	}

	if config.Type == "" {
		config.Type = "yaml"
	}

	viper.AddConfigPath(config.Path)
	viper.SetConfigType(config.Type)

	viper.AutomaticEnv()
	viper.SetEnvPrefix("APPLICATION")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	for i, name := range config.Names {
		viper.SetConfigName(name)

		var err error
		if i == 0 {
			err = viper.ReadInConfig()
		} else {
			err = viper.MergeInConfig()
		}

		if err != nil {
			return fmt.Errorf("failed to load config '%s': %w", name, err)
		}

		config.Logger.Info("Config loaded successfully",
			zap.String("config", name+"."+config.Type))
	}

	if err := validateConfig(); err != nil {
		return fmt.Errorf("configuration validation failed: %v", err)
	}

	if err := setupConfigWatcher(config.Logger); err != nil {
		config.Logger.Warn("Failed to setup config watcher", zap.Error(err))
	}

	config.Logger.Info("All configurations initialized successfully",
		zap.Strings("config_files", config.Names),
		zap.String("config_path", config.Path),
	)

	return nil
}

func validateConfig() error {
	if _, err := LoadJWTConfig(); err != nil {
		return err
	}
	return nil
}

func setupConfigWatcher(log *zap.Logger) error {
	viper.WatchConfig()
	viper.OnConfigChange(func(e fsnotify.Event) {
		log.Info("Configuration file changed",
			zap.String("file", e.Name),
			zap.String("operation", e.Op.String()),
		)

		if err := validateConfig(); err != nil {
			log.Error("Invalid configuration after change", zap.Error(err))
		}
	})
	return nil
}
