package mammal

import (
	"fmt"
	"lab4/animal"
)

type Mammal struct {
	animal.Animal
	FurColor string
	BodyTemp float64 // температура тела
}

func NewMammal(name, species string, age int, weight float64, furColor string, bodyTemp float64) *Mammal {
	an := animal.Animal{name, species, age, weight}
	mam := Mammal{an, furColor, bodyTemp}
	return &mam
}

func (m *Mammal) PrintInfo() {
	fmt.Printf("=== Info bout mammal ===\n")
	fmt.Printf("Mammals name: %s\n", m.Name)
	fmt.Printf("What species: %s\n", m.Species)
	fmt.Printf("Age: %d лет\n", m.Age)
	fmt.Printf("Weight: %.1f кг\n", m.Weight)
	fmt.Printf("Color of wool: %s\n", m.FurColor)
	fmt.Printf("Temp of body: %.1f°C\n", m.BodyTemp)
	fmt.Printf("\n")
}

func (m *Mammal) PrintShortInfo() {
	fmt.Printf("Млекопитающее: %s (%s), возраст: %d лет, цвет шерсти: %s\n", m.Name, m.Species, m.Age, m.FurColor)
}

func (m *Mammal) MakeSound() {
	fmt.Printf("%s издает млекопитающий звук\n", m.Name)
}

func (m *Mammal) Tame() {
	fmt.Printf("Вы приручили млекопитающее!\n")
}

func (m *Mammal) Feed() {
	fmt.Printf("Вы покормили млекопитающее\n")
}
