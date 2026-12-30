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


// 2. Idiomatic Error Handling (if err != nil)

// Go does not use try/catch exceptions. Instead, functions return an error value, and you check and return immediately after each step.

func readUserConfig(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err) // Early return
	}

	if len(data) == 0 {
		return "", errors.New("config file is empty") // Early return
	}

	return string(data), nil
}



// Early Return Inside Loops (Searching / Short-Circuiting)
// When searching for an item or validating a list, returning early stops unnecessary iterations as soon as the answer is known.

func containsAdmin(roles []string) bool {
	for _, role := range roles {
		if role == "admin" {
			return true // Found what we need; no need to check the rest of the slice
		}
	}
	return false
}



// HTTP Handlers (Preventing Execution After Response)

// In Go web servers (net/http), writing an error response with http.Error does not stop the function from running. You must follow it with a bare return so the handler doesn't keep executing and overwrite the response.

func profileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return // Crucial: stops execution here
	}

userID := r.URL.Query().Get("id")
	if userID == "" {
		http.Error(w, "Missing user ID", http.StatusBadRequest)
		return // Crucial: stops execution here
	}

	fmt.Fprintf(w, "Showing profile for user %s", userID)
}



// Early Return with defer (Resource Cleanup)

// Early returns work seamlessly with Go's defer statement. Even if a function exits early on line 4, any defer registered before that point will still execute to clean up resources like open files or database locks.

func processFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close() // Guaranteed to run on ANY return below

	buf := make([]byte, 100)
	n, err := file.Read(buf)
	if err != nil {
		return err // file.Close() still runs automatically!
	}

	if n == 0 {
		return errors.New("nothing to process") // file.Close() still runs!
	}
	fmt.Println("Processed bytes:", n)
	return nil
}



// Early Return with Named Return Values

// If a function uses named return values, you can combine explicit values or naked returns with early exits—though explicit returns are generally clearer in longer functions.

func divide(a, b float64) (result float64, err error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero") // Explicit early return
	}

	result = a / b
	return result, nil
}



// Why Go Favors Early Returns

// • Reduces cognitive load: You don't have to keep track of multiple open if conditions in your head while reading down the function.
// • Aligns the happy path: Reading down the left margin shows the normal flow of the program, while indented blocks handle edge cases and errors.
// • Eliminates else blocks: Keeping code flat makes refactoring and adding new validation rules much easier.


// With early return, you stand at the door and say:
// "If you don't meet this condition, leave now. If you pass all the doors, you're in the right place to do the work."
// That is why idiomatic Go code often looks like a list of guards at the top, followed by one clean block of logic at the bottom.
