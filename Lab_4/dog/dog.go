package dog

import (
	"fmt"
	"lab4/mammal"
)

type Dog struct {
	*mammal.Mammal
	breed   string
	trained bool
}

func NewDog(name, species string, age int, weight float64, furColor string, bodyTemp float64, breed string, trained bool) *Dog {
	mam := mammal.NewMammal(name, species, age, weight, furColor, bodyTemp)
	dog := Dog{mam, breed, trained}
	return &dog
}

func (d *Dog) PrintInfo() {
	fmt.Printf("=== Info bout dog ===\n")
	fmt.Printf("Nickname: %s\n", d.Name)
	fmt.Printf("Breed: %s\n", d.breed)
	fmt.Printf("Species: %s\n", d.Species)
	fmt.Printf("Age: %d лет\n", d.Age)
	fmt.Printf("Weight: %.1f кг\n", d.Weight)
	fmt.Printf("Color of wool: %s\n", d.FurColor)
	fmt.Printf("Temp of body: %.1f°C\n", d.BodyTemp)
	fmt.Printf("Is the dog trained? : %t\n", d.trained)
	fmt.Printf("\n")
}

func (d *Dog) PrintShortInfo() {
	fmt.Printf("Собака: %s, порода: %s, возраст: %d лет, окрас: %s\n", d.Name, d.breed, d.Age, d.FurColor)
}

func (d *Dog) MakeSound() {
	fmt.Printf("%s говорит: Гав-гав-гав!\n", d.Name)
}

func (d *Dog) Tame() {
	fmt.Printf("Вы приручили собаку! Теперь она ваш верный друг\n")
}

func (d *Dog) Feed() {
	fmt.Printf("Вы покормили собаку косточкой\n")
}

func (d *Dog) Fetch() {
	fmt.Printf("%s приносит палку\n", d.Name)
}
