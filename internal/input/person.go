package input

import (
	"errors"
	"fmt"
	"log"

	"github.com/Babahasko/kkal_calc/internal/person"
)

var ErrTooManyValues error = errors.New("too many values")

func ReadPerson() (person.Person, error) {
	human := person.Person{}
	var inputGender string
	fmt.Print("Ваш пол (м/ж): ")
	n, err := fmt.Scan(&inputGender)
	
	if n > 1 {
		return human, ErrTooManyValues
	}

	if err != nil {
		return human, err
	}

	switch inputGender {
	case "м":
		human.Gender = person.Male
	case "ж":
		human.Gender = person.Female
	default:
		log.Fatal("Invalid gender")
	}
	
	fmt.Println("Выберите уровень физической активности:")
	fmt.Println("1.4 - Сидячий образ жизни")
	fmt.Println("1.6 - Низкая активность")
	fmt.Println("1.9 - Средняя активность")
	fmt.Println("2.2 - Тяжелый физический труд")

	fmt.Print("Введите коэффициент: ")
	fmt.Scan(&human.Activity)

	fmt.Print("Введи ваш вес, кг: ")
	fmt.Scan(&human.Weight)

	fmt.Print("Введите ваш вес без жира, кг: ")
	fmt.Scan(&human.WeightWithoutFat)

	fmt.Print("Введите ваш рост, см: ")
	fmt.Scan(&human.Height)

	fmt.Print("Введите ваш возраст(полных лет): ")
	fmt.Scan(&human.Age)

	return human, nil
}