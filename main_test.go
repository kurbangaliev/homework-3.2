package main

import (
	"fmt"
	"testing"
)

// func TestCities(t *testing.T) { calls main.functions
// for a valid return value.
func TestCities(t *testing.T) {
	var cities []string

	cities = append(cities, "San Francisco")
	cities = append(cities, "Paris")
	cities = append(cities, "Moscow")
	cities = append(cities, "New York")
	cities = append(cities, "Budapest")
	cities = append(cities, "Almaty")
	cities = append(cities, "Astana")
	cities = append(cities, "Vienna")

	if len(cities) != 8 {
		t.Errorf(`Init cities = %d, %d, want match for %#q`, len(cities), 8, cities)
	}

	cities = addCity(cities, "Saint Petersburg")
	if len(cities) != 9 {
		t.Errorf(`Init cities = %d, %d, want match for %#q`, len(cities), 9, cities)
	}

	fmt.Println("Remove Saint Petersburg")
	cities = removeCity(cities, "Saint Petersburg")
	if len(cities) != 8 {
		t.Errorf(`Init cities = %d, %d, want match for %#q`, len(cities), 8, cities)
	}

	var findCityIndex int
	var findCityName string
	findCityIndex, findCityName = findCity(cities, "Almaty")
	fmt.Printf("Finded index of City=%s is %d\n", findCityName, findCityIndex)

	if findCityIndex != 5 {
		t.Errorf(`Finded cities = %d, %d, want match for %#q`, findCityIndex, 5, cities)
	}

	findCityIndex, findCityName = findCity(cities, "Saint Petersburg")
	fmt.Printf("Finded index of City=%s is %d\n", findCityName, findCityIndex)
	if findCityIndex != -1 {
		t.Errorf(`Finded cities = %d, %d, want match for %#q`, findCityIndex, 5, cities)
	}
}
