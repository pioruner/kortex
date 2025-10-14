package termex

import (
	"path/filepath"

	"github.com/pioruner/kortex/pkg/config"
	"github.com/pioruner/kortex/pkg/logme"
)

var lme = logme.New(".", "termex")
var v = config.New("termex", "", lme)
var tx = []Termex{}
var port = "string"

func LoadSetts(name, path string) {
	cfgPath := filepath.Join(path, "configs", name+".yaml")

	if err := v.ReadInConfig(); err != nil {
		lme.W("Ошибка при создании каталога configs", "cfg", err)

		v.Set("General.Port", "192.168.0.100:4196")
		v.Set("General.Ids", []string{"0x00000001", "0x00000002"})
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
			lme.W("Не найден параметр Port, используется значение по умолчанию", "port", "192.168.0.100:4196")
			v.Set("General.Port", "192.168.0.100:4196")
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
	port = v.GetString("General.Port")
	for _, j := range v.GetStringSlice("General.Ids") {
		tx = append(tx, Termex{Id: j, Name: v.GetString(j + ".Name"), Sp: 20})
	}
	listLoaded()
}

func listLoaded() {
	// Проверочный вывод
	ids := v.GetStringSlice("General.Ids")
	lme.I("Конфиг", "port", v.GetString("General.Port"))
	lme.I("Список устройств", "id", ids)
	for _, id := range ids {
		lme.I("Настройки устройства", "id", id)
		lme.I("Настройки устройства", "name", v.GetString(id+".Name"))
	}
}
