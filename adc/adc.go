package adc

import (
	"fmt"

	objects "github.com/pioruner/kortex/devices"
)

type ADC struct {
	Name    string
	Voltage float64
}

func (a *ADC) Init() {
	fmt.Printf("[%s] ADC initialized\n", a.Name)
}

func (a *ADC) Run() {
	a.Voltage = 3.3 // пример измерения
	fmt.Printf("[%s] ADC reading %.2f V\n", a.Name, a.Voltage)
}

func (a *ADC) Status() string {
	return fmt.Sprintf("[%s] ADC voltage=%.2f", a.Name, a.Voltage)
}

// Регистрация типа через init()
func init() {
	objects.Register("adc", func(name string) objects.Device {
		return &ADC{Name: name, Voltage: 0}
	})
}
