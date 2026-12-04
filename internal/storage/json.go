package storage

import (
	"encoding/json"
	"os"

	"github.com/Babahasko/kkal_calc/internal/person"
)

func SavePerson(p person.Person, filename string) error {
	data, err := json.MarshalIndent(p, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func LoadPerson(filename string) (person.Person, error) {
	var p person.Person

	data, err := os.ReadFile(filename)
	if err != nil {
		return p, err
	}

	err = json.Unmarshal(data, &p)
	if err != nil {
		return p, err
	}

	return p, nil
}