package objects

import (
	"fmt"
)

type Device interface {
	Init()
	Run()
	Status() string
}

// Фабричная функция
type DeviceFactory func(name string) Device

var registry = map[string]DeviceFactory{}
var Devices []Device

// Регистрация типа устройства
func Register(typ string, factory DeviceFactory) {
	if _, ok := registry[typ]; ok {
		panic(fmt.Sprintf("device type '%s' already registered", typ))
	}
	registry[typ] = factory
}

// Создать все устройства по конфигу
func CreateFromConfig(cfg map[string]string) {
	Devices = []Device{}
	for typ, name := range cfg {
		factory, ok := registry[typ]
		if !ok {
			fmt.Printf("unknown device type '%s', skipping\n", typ)
			continue
		}
		dev := factory(name)
		dev.Init()
		Devices = append(Devices, dev)
	}
}

// Список зарегистрированных типов (для отладки)
func ListTypes() []string {
	keys := make([]string, 0, len(registry))
	for k := range registry {
		keys = append(keys, k)
	}
	return keys
}
