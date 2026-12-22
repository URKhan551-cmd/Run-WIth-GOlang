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

// • Self-Documenting Signatures: Without names, func yearsUntilEvents(age int) (int, int, int) forces callers to guess which int represents which milestone. Naming them in the signature makes the contract clear at a glance.
// • Automatic Zero-Value Initialization: Writing (yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental int) in the signature acts identically to putting var yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental int at line 1 of the function body—each starts at 0.
// • Use = Instead of :=: Because those variables already exist from the signature, assign to them using = (yearsUntilAdult = 18 - age). Using := would trigger a compiler error (no new variables on left side of :=).
// • How Naked Returns Work: When Go hits return with no arguments, it grabs whatever values are currently stored in those named return variables and sends them back in the exact order listed in the signature.
