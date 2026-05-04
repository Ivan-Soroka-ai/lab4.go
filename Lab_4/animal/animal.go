package animal

import (
	"fmt"
)

type AnimalInterface interface {
	PrintInfo()
	PrintShortInfo()
	Tame()
	MakeSound()
	Feed()
}

type Animal struct {
	Name    string
	Species string
	Age     int
	Weight  float64
}

// Конструкторы
func NewAnimal(Name, Species string, Age int, Weight float64) *Animal {
	an := Animal{Name, Species, Age, Weight}
	return &an
}

func (a *Animal) PrintInfo() {
	fmt.Printf("=== Info bout animal ===\n")
	fmt.Printf("Animals name: %s\n", a.Name)
	fmt.Printf("What species: %s\n", a.Species)
	fmt.Printf("Age: %d\n", a.Age)
	fmt.Printf("Weight: %.1f kg\n", a.Weight)
	fmt.Printf("\n")
}

func (a *Animal) PrintShortInfo() {
	fmt.Printf("Животное: %s (%s), возраст: %d лет\n", a.Name, a.Species, a.Age)
}

func (a *Animal) MakeSound() {
	fmt.Printf("%s издает звук\n", a.Name)
}

func (a *Animal) Tame() {
	fmt.Printf("Вы приручили животное!\n")
}

func (a *Animal) Feed() {
	fmt.Printf("Вы покормили животное\n")
}
