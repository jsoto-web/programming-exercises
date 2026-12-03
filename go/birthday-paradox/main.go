
package main

import (
	"fmt"
	"math/rand"
)

const (
	daysInYear = 365
	trials     = 10000
)

// Checks whether at least two people share a birthday.
func hasSharedBirthday(people int, rng *rand.Rand) bool {
	birthdays := make(map[int]bool)

	for i := 0; i < people; i++ {
		birthday := rng.Intn(daysInYear) + 1

		if birthdays[birthday] {
			return true
		}

		birthdays[birthday] = true
	}

	return false
}

// Runs the experiment and calculates the probability.
func simulate(people int, rng *rand.Rand) float64 {
	successes := 0

	for i := 0; i < trials; i++ {
		if hasSharedBirthday(people, rng) {
			successes++
		}
	}

	return float64(successes) / float64(trials)
}

func main() {
	rng := rand.New(rand.NewSource(rand.Int63()))

	fmt.Printf("%-25s %s\n",
		"People in the room",
		"Probability of shared birthday")

	fmt.Println("-----------------------------------------------")

	for people := 10; people <= 100; people += 10 {
		probability := simulate(people, rng)

		fmt.Printf("%-25d %.3f\n", people, probability)
	}
}
