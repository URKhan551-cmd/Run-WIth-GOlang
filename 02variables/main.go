package main

import "fmt"

// jwtToken := 34500 // inside of scope i can use := vulrus operator but outside we canot use it 
const LoginToken string = "jhdhhsjdjha" // this is a public key it mean it start from capital letter.
// whenever we use first capital letter it would become public variables any file can accept this.


func main(){
	var username string = "UMAIR"
	fmt.Println(username)
	fmt.Printf("Variable is of type: %T \n", username)

	var isLoggedIn bool = true
	fmt.Println(isLoggedIn)
	fmt.Printf("Variable is of type: %T \n", isLoggedIn)
	
	
	var smallValue uint8 = 255
	fmt.Println(smallValue)
	fmt.Printf("Variable is of type: %T \n", smallValue)


	var smallFloat float32 = 255.455565455772211244
	fmt.Println(smallFloat)
	fmt.Printf("Variable is of type: %T \n", smallFloat)


	var largeFloat float64 = 255.455565455772211244
	fmt.Println(largeFloat)
	fmt.Printf("Variable is of type: %T \n", largeFloat)

	// default value and some aliases
	var anotherVariable int 
	fmt.Println(anotherVariable)
	fmt.Printf("Variable is of type: %T \n", anotherVariable)

	// empty string nothing inside of it
	var anotherVariable2 string
	fmt.Println(anotherVariable2)
	fmt.Printf("Variable is of type: %T \n", anotherVariable2)

	// false value from the beginning of assignment
	var anotherVariable3 bool 
	fmt.Println(anotherVariable3)
	fmt.Printf("Variable is of type: %T \n", anotherVariable3)


	// imlicit way of declaring type or infering
	var website = "learningUr.in"
	fmt.Println(website)

	// without var how to declaring variables
	numberOfUser := 3000
	fmt.Println(numberOfUser)

	fmt.Println(LoginToken)
	fmt.Printf("Variable is of type: %T \n", LoginToken)
}