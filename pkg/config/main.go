package config

import (
	"os"
	"path/filepath"

	"github.com/pioruner/kortex/pkg/logme"
	"github.com/spf13/viper"
)

func New(name, path string, lme *logme.LogMe) *viper.Viper {
	if name == "" {
		name = "config"
	}
	if path == "" {
		path = "."
	}

	v := viper.New()

	configDir := filepath.Join(path, "configs")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		lme.E("Ошибка при создании каталога configs", err)
	}

	v.SetConfigName(name)
	v.SetConfigType("yaml")
	v.AddConfigPath(configDir)

	return v
}
