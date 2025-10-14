package termex

import (
	"os"
	"path/filepath"

	"github.com/pioruner/kortex/pkg/logme"
	"github.com/spf13/viper"
)

var lme = logme.New(".", "termex")

func config(name, path string) *viper.Viper {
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

func LoadSetts(name, path string) {
	if name == "" {
		name = "termex"
	}
	if path == "" {
		path = "."
	}

	v := config(name, path)
	cfgPath := filepath.Join(path, "configs", name+".yaml")

	if err := v.ReadInConfig(); err != nil {
		lme.W("Ошибка при создании каталога configs", "cfg", err)

		v.Set("General.Port", "192.168.0.100")
		v.Set("General.Ids", []string{"00000001", "00000002"})
		for _, id := range v.GetStringSlice("General.Ids") {
			v.Set(id+".Port", "COM4")
			v.Set(id+".Name", "Termex")
		}

		if err := v.WriteConfigAs(cfgPath); err != nil {
			lme.E("Ошибка записи дефолтного конфига", err)
			return
		}
		lme.I("Создан новый конфиг", "path", cfgPath)
	} else {
		lme.I("Загружен конфиг", "file", v.ConfigFileUsed())
		if !v.IsSet("General.Port") {
			lme.W("Не найден параметр Port, используется значение по умолчанию", "port", "192.168.0.100")
			v.Set("General.Port", "192.168.0.100")
		}
		ids := v.GetStringSlice("General.Ids")
		for _, id := range ids {
			if !v.IsSet(id + ".Name") {
				lme.W("Не найден параметр Name, используется значение по умолчанию", "id", id)
				v.Set(id+".Name", "Termex")
			}
		}
		if err := v.WriteConfig(); err != nil {
			lme.E("Не удалось обновить конфиг", err)
		}
	}

	// Проверочный вывод
	ids := v.GetStringSlice("General.Ids")
	lme.I("Конфиг", "port", v.GetString("General.Port"))
	lme.I("Список устройств", "id", ids)
	for _, id := range ids {
		lme.I("Настройки устройства", "id", id)
		lme.I("Настройки устройства", "name", name)
	}
}
