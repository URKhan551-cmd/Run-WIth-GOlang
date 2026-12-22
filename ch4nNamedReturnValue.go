// Named return values pre-declare your return variables right in the function signature, 
// automatically initializing them to their zero values so you can assign to them inside 
// the function and exit with a bare return (a "naked" return).

package main

import "fmt"

// yearsUntilAdult, yearsUntilDrinking, and yearsUntilCarRental
// are pre-declared as int variables initialized to 0.
func yearsUntilEvents(age int) (yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental int) {
	yearsUntilAdult = 18 - age
	if yearsUntilAdult < 0 {
		yearsUntilAdult = 0
	}

	yearsUntilDrinking = 21 - age
	if yearsUntilDrinking < 0 {
		yearsUntilDrinking = 0
	}

	yearsUntilCarRental = 25 - age
	if yearsUntilCarRental < 0 {
		yearsUntilCarRental = 0
	}

	// Naked return: automatically returns yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental
	return
}

func main() {
	adult, drinking, rental := yearsUntilEvents(19)
	fmt.Printf("Adult: %d, Drinking: %d, Car Rental: %d\n", adult, drinking, rental)
	// Output: Adult: 0, Drinking: 2, Car Rental: 6
}


