package main

import (
	"fmt"
)

func addCity(cities []string, name string) []string {

	return append(cities, name)
}

func removeCity(cities []string, name string) []string {
	var newCities []string
	for _, city := range cities {
		if city != name {
			newCities = append(newCities, city)
		}
	}
	return newCities
}

func findCity(cities []string, name string) (int, string) {
	for i, city := range cities {
		if city == name {
			return i, city
		}
	}
	return -1, ""
}

func main() {
	fmt.Println("Home work 3.1")

	var cities []string

	cities = append(cities, "San Francisco")
	cities = append(cities, "Paris")
	cities = append(cities, "Moscow")
	cities = append(cities, "New York")
	cities = append(cities, "Budapest")
	cities = append(cities, "Almaty")
	cities = append(cities, "Astana")
	cities = append(cities, "Vienna")

	cities = addCity(cities, "Saint Petersburg")

	fmt.Println(cities)

	fmt.Println("Remove Saint Petersburg")
	cities = removeCity(cities, "Saint Petersburg")
	fmt.Println(cities)

	var findCityIndex int
	var findCityName string
	findCityIndex, findCityName = findCity(cities, "Almaty")
	fmt.Printf("Finded index of City=%s is %d\n", findCityName, findCityIndex)

	findCityIndex, findCityName = findCity(cities, "Saint Petersburg")
	fmt.Printf("Finded index of City=%s is %d\n", findCityName, findCityIndex)
}
