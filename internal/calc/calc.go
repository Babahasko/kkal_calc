package calc

import (
	"github.com/Babahasko/kkal_calc/internal/person"
)

// BM - базовый метаболизм
type BM float64

type BMFormula struct {
	Name string
	Formula func(p person.Person) BM
}

var BMFormulas = []BMFormula{
	{
		Name: "Харрисса - Бенедикта",
		Formula: HarrisBenedict,
	},
	{
		Name: "Мифлина - Сан Жерон",
		Formula: MifflinSanJeron,
	},
	{
		Name: "Кетча - Макардла",
		Formula: KetchMakardla,
	},
	{
		Name: "Тома Венуто",
		Formula: TomVenuto,
	},
	{
		Name: "Брин",
		Formula: Brin,
	},

}

func HarrisBenedict(p person.Person) BM {
	var result float64
	switch p.Gender {
	case person.Male:
		result = 66 + (13.7 * p.Weight) + (5*p.Height) - (6.76*float64(p.Age)) * p.Activity
	case person.Female:
		result = 655 + (9.6 * p.Weight) + (1.8*p.Height) - (4.7*float64(p.Age)) * p.Activity
	}
	return BM(result)
}

func MifflinSanJeron(p person.Person) BM {
	var result float64
	switch p.Gender {
	case person.Male:
		result = (10 * p.Weight + 6.25 * p.Height - 5*float64(p.Age)+5)*p.Activity
	case person.Female:
		result = (10 * p.Weight + 6.25 * p.Height - 5*float64(p.Age)-161)*p.Activity
	}
	return BM(result)
}

func KetchMakardla(p person.Person) BM {
	var result float64
	result = 370 + 21.6*p.WeightWithoutFat
	return BM(result)
}

func TomVenuto(p person.Person) BM {
	var result float64
	switch p.Gender {
	case person.Male:
		result = 66 + (13.7 * p.Weight) + (5 * p.Height) - (6.8 * float64(p.Age))
	case person.Female:
		result = 665 + (9.6 * p.Weight) + (1.8 * p.Height) - (4.7 * float64(p.Age))
	}
	return BM(result)
}

func Brin(p person.Person) BM {
	return BM(p.Weight*32)
}