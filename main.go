package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	fmt.Println("Spaceline          Days Trip type   Price")
	fmt.Println("=========================================")
	var spaceLine string
	var tripType string
	const distanceToMars = 62100000
	const secondsInHour = 3600

	for range 10 {
		num := rand.IntN(3)
		speed := (rand.IntN(15) + 16) //km/s
		price := speed + 20.0
		days := (distanceToMars / (speed * secondsInHour)) / 24
		switch num {
		case 0:
			spaceLine = "Space Adventures"
		case 1:
			spaceLine = "SpaceX"
		case 2:
			spaceLine = "Virgin Galactic"
		}

		switch trip := rand.IntN(2); trip {
		case 0:
			tripType = "One-way"
		case 1:
			tripType = "Round-trip"
			price *= 2
		}

		fmt.Printf("%-16v %6v %-11v $ %3v", spaceLine, days, tripType, price)
		fmt.Println()
	}

}
