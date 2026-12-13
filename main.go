package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/Babahasko/kkal_calc/internal/calc"
	"github.com/Babahasko/kkal_calc/internal/input"
	"github.com/Babahasko/kkal_calc/internal/person"
	"github.com/Babahasko/kkal_calc/internal/storage"
)


const filename = "person.json"

func main() {
	var human person.Person

	human, err := storage.LoadPerson(filename)

	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Fatal(err)
		}

		fmt.Println("Данные не найдены. Необходимо заполнить профиль.")

		human, err = input.ReadPerson()
		if err != nil {
			log.Fatal(err)
		}

		if err := storage.SavePerson(human, filename); err != nil {
			log.Fatal(err)
		}

		fmt.Println("Данные успешно сохранены!")
	} else {
		fmt.Println("Данные успешно загружены!")
		fmt.Printf("Пол: %v\n", human.Gender)
		fmt.Printf("Активность: %.2f\n",human.Activity)
		fmt.Printf("Вес: %.2f\n",human.Weight)
		fmt.Printf("Вес без жира: %.2f\n",human.WeightWithoutFat)
		fmt.Printf("Рост: %.2f\n",human.Height)
		fmt.Printf("Возраст: %d\n",human.Age)
		fmt.Println()
	}
	
	fmt.Println("Базовый расход по формулам")

	for _, formula := range calc.BMFormulas {
		result := formula.Formula(human)
		fmt.Printf("%s:\n%s\n", formula.Name, formula.Description)
		fmt.Printf("%.2f ккал\n", result)
		fmt.Println()
	}
}