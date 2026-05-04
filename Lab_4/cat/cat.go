package cat

import (
	"fmt"
	"lab4/mammal"
)

type Cat struct {
	*mammal.Mammal
	breed    string
	isIndoor bool
}

func NewCat(name, species string, age int, weight float64, furColor string, bodyTemp float64, breed string, isIndoor bool) *Cat {
	mam := mammal.NewMammal(name, species, age, weight, furColor, bodyTemp)
	cat := Cat{mam, breed, isIndoor}
	return &cat
}

func (c *Cat) PrintInfo() {
	fmt.Printf("=== Info bout cat ===\n")
	fmt.Printf("Nickname: %s\n", c.Name)
	fmt.Printf("Breed: %s\n", c.breed)
	fmt.Printf("Species: %s\n", c.Species)
	fmt.Printf("Age: %d лет\n", c.Age)
	fmt.Printf("Weight: %.1f кг\n", c.Weight)
	fmt.Printf("Color of wool: %s\n", c.FurColor)
	fmt.Printf("Temp of body: %.1f°C\n", c.BodyTemp)
	fmt.Printf("Is the cat domestic? : %t\n", c.isIndoor)
	fmt.Printf("\n")
}

func (c *Cat) PrintShortInfo() {
	fmt.Printf("Кот: %s, порода: %s, возраст: %d лет, окрас: %s\n", c.Name, c.breed, c.Age, c.FurColor)
}

func (c *Cat) MakeSound() {
	fmt.Printf("%s говорит: Мяу-мяу-мяу!\n", c.Name)
}

func (c *Cat) Tame() {
	fmt.Printf("Вы приручили кота! Теперь он ваш питомец\n")
}

func (c *Cat) Feed() {
	fmt.Printf("Вы покормили кота рыбкой\n")
}

func (c *Cat) Purr() {
	fmt.Printf("%s мурлычет: мрррррр...\n", c.Name)
}
