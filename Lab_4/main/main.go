package main

import (
	"fmt"
	"lab4/animal"
	"lab4/cat"
	"lab4/dog"
	"lab4/mammal"
)

func main() {
	animal1 := animal.NewAnimal("Noname", "Unknown species", 2, 5.5)
	animal1.PrintInfo()
	animal1.PrintShortInfo()
	animal1.MakeSound()
	animal1.Feed()
	animal1.Tame()
	fmt.Println()

	mammal1 := mammal.NewMammal("Homa", "Hamster", 1, 0.05, "White", 37.5)
	mammal1.PrintInfo()
	mammal1.MakeSound()
	mammal1.Feed()
	mammal1.Tame()
	fmt.Println()

	cat1 := cat.NewCat("Musya", "Cat domestic", 5, 4.2, "Ginger", 38.2, "Mein-kun", true)
	cat1.PrintInfo()
	cat1.MakeSound()
	cat1.Purr()
	cat1.Feed()
	cat1.Tame()
	cat1.PrintShortInfo()
	fmt.Println()

	dog1 := dog.NewDog("Rex", "Dog domestic", 4, 25.5, "Black", 38.5, "German shepherd", true)
	dog1.PrintInfo()
	dog1.MakeSound()
	dog1.Fetch()
	dog1.Feed()
	dog1.Tame()
	dog1.PrintShortInfo()
	fmt.Println()

	// Полиморфизм
	fmt.Printf("========== Полиморфизм ==========\n")
	fmt.Println("Вывод краткой информации для всех животных:\n")

	animals := []animal.AnimalInterface{animal1, mammal1, cat1, dog1}
	for _, a := range animals {
		a.PrintShortInfo()
	}
	fmt.Println("\nВывод звуков для всех животных:")
	fmt.Println()
	for _, a := range animals {
		a.MakeSound()
	}

	fmt.Println("\nКормление всех животных:")
	fmt.Println()
	for _, a := range animals {
		a.Feed()
	}

	fmt.Println("\nПриручение всех животных:")
	fmt.Println()
	for _, a := range animals {
		a.Tame()
	}
}
