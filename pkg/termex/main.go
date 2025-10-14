package termex

import (
	"fmt"

	"github.com/spf13/viper"
)

func LoadSetts(name, path string) {
	if name == "" {
		name = "congif"
	}
	if path == "" {
		path = "$HOME/.appname"
	}
	viper.SetConfigName(name)
	viper.AddConfigPath(path)
	viper.SetDefault("Id", 0)
	viper.SetDefault("Port", "COM4")
	viper.SetDefault("Name", "Termex")
	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("fatal error config file: %w", err))
	}

}
