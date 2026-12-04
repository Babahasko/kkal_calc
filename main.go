package main

import (
	"fmt"
	"log"
)

type GenderType string

const (
	Male GenderType = "male"
	Female GenderType = "female"
)
type Person struct {
	Gender GenderType
	Activity float64
	Weight float64
	WeightWithoutFat float64
	Height float64
	Age int
}

func main() {
	human := Person{}
	var inputGender string
	fmt.Print("Ваш пол (м/ж): ")
	n, err := fmt.Scan(&inputGender)
	
	if n > 1 {
		log.Fatal("Too Many Values")
	}

	if err != nil {
		log.Fatal(err)
	}

	switch inputGender {
	case "м":
		human.Gender = Male
	case "ж":
		human.Gender = Female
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

	fmt.Println(human)
}