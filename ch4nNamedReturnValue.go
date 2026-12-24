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

// This lesson separates named return values from naked returns—teaching you that naming your return types is almost always a win for readability, while omitting return values with a bare return should be used sparingly.

// 1. The Core Distinction: Naming vs. Naked Returns

// Many beginners assume that if we name our return values in the signature, we must use a bare return at the end. Look closely at 
	// the first calculator example in our lesson—it actually combines named returns with explicit returns:
// go
func calculator(a, b int) (mul, div int, err error) {
    if b == 0 {
        return 0, 0, errors.New("can't divide by zero") // Explicit return!
    }
    mul = a * b
    div = a / b
    return mul, div, nil // Explicit return!
}
// Use code with caution.
// • Named Return Values = Putting labels (mul, div int, err error) in the function header so readers know what each return slot means.
// • Naked Return = Writing return by itself with nothing after it.

//'When a function returns multiple values of the same type—like (int, int, error)—the caller has no way to tell which int comes first without reading the function body or external docs:
//'• Does (int, int) return (quotient, remainder) or (remainder, quotient)?
// • Does (string, string) return (firstName, lastName) or (email, username)?
// Adding names (mul, div int, err error) turns the function signature itself into built-in documentation. In your code editor (like VS Code), hovering over calculator(...) immediately shows those parameter names in the tooltip.


// Why "Less Code" Can Become a Readability Trap

// we could rewrite calculator using a naked return like this:

func calculator2(a, b int) (mul, div int, err error) {
    if b == 0 {
        err = errors.New("can't divide by zero")
        return // Naked return: sends back 0, 0, err
    }
    mul = a * b
    div = a / b
    return // Naked return: sends back mul, div, nil
}

// Notice why the lesson warns "though we probably should [write all return values]":

// • Cognitive Load: With a naked return, your brain has to keep a mental 
// scoreboard of what values mul, div, and err currently hold at every exit point.
// • Explicit Returns Are Crystal Clear: Writing return mul, div, nil takes two extra 
// seconds to type, removes all guesswork for anyone reading the line later, and prevents accidental bugs if someone adds extra logic between setting a variable and hitting return



