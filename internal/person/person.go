package person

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