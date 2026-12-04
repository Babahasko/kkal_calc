package calc

import (
	"github.com/Babahasko/kkal_calc/internal/person"
)

type BM float64

func HarrisBenedict(p person.Person) BM {
	var result float64
	switch p.Gender {
	case person.Male:
		result = 655 + (9.6 * p.Weight) + (1.8*p.Height) - (4.7*float64(p.Age)) * p.Activity
	case person.Female:
		result = 66 + (13.7 * p.Weight) + (5*p.Height) - (6.76*float64(p.Age)) * p.Activity
	}
	return BM(result)
}