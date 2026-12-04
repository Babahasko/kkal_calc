package person

type GenderType string

const (
	Male   GenderType = "мужской"
	Female GenderType = "женский"
)

type Person struct {
	Gender           GenderType `json:"gender"`
	Activity         float64    `json:"activity"`
	Weight           float64    `json:"weight"`
	WeightWithoutFat float64    `json:"weight_without_fat"`
	Height           float64    `json:"height"`
	Age              int        `json:"age"`
}