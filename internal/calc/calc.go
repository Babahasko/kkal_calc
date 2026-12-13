package calc

import (
	"github.com/Babahasko/kkal_calc/internal/person"
)

// BM - базовый метаболизм
type BM float64

type BMFormula struct {
	Name string
	Description string
	Formula func(p person.Person) BM
}

var BMFormulas = []BMFormula{
	{
		Name: "Харрисса - Бенедикта",
		Description: "Уравнение разработали в 1919 году, оно учитывает рост, вес, возраст и пол, а также коэффициент физической активности",
		Formula: HarrisBenedict,
	},
	{
		Name: "Мифлина - Сан Жерон",
		Description: "Относительно новая формула, которую вывели в 2005 году. Предполагаю, что используется в аппарате inBody для суточной нормы калорий. Поправил коэфициент, чекнуть потом",
		Formula: MifflinSanJeron,
	},
	{
		Name: "Кетча - Макардла",
		Description: "Не учитывает пол, вес и рост человека, но в расчет принимается жировая масса тела. Предполагаю, что используется в аппарате inBody для базового метаболизма. 1 раз-совпали значения.",
		Formula: KetchMakardla,
	},
	{
		Name: "Тома Венуто",
		Description: "Разработал формулу бодибилдер Том Венуто, поэтому считается, что она особенно популярна среди спортсменов.",
		Formula: TomVenuto,
	},
	{
		Name: "Брин",
		Description: "Ютубер, который особо не парится. Для похудения дифицит сами создаем. Корректируя раз в неделю.",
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