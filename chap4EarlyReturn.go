// early return (also known as a guard clause) is a coding pattern where a function exits as soon as it encounters a failure, invalid input, or edge case, rather than wrapping the main logic inside deep if/else blocks.
// In Go, early returns are one of the most important idiomatic patterns—so much so that the official Go style guide explicitly recommends avoiding else blocks when the if body ends in a return.


// *Input Validation (Guard Clauses)

// Instead of nesting your "happy path" inside multiple checks, validate inputs at the top of the function and exit immediately if something is wrong.
// Without Early Return (Deep Nesting):
func registerUser(username, email string, age int) error {
	if username != "" {
		if email != "" {
			if age >= 18 {
				// Actual logic buried 3 levels deep
				fmt.Println("User registered:", username)
				return nil
			} else {
				return errors.New("must be 18 or older")
			}
		} else {
			return errors.New("email is required")
		}
	} else {
		return errors.New("username is required")
	}
}


// With Early Return (Flat & Readable):

func registerUser(username, email string, age int) error {
	if username == "" {
		return errors.New("username is required")
	}
	if email == "" {
		return errors.New("email is required")
	}
	if age < 18 {
		return errors.New("must be 18 or older")
	}

	// Happy path stays cleanly at the left margin
	fmt.Println("User registered:", username)
	return nil
}
