package main

import (
	"fmt" 
	"bufio" 
	"os"
)

func main(){
	fmt.Println("Welcome to our app")
	fmt.Println("Please Rate the pizza")

	reader := bufio.NewReader(os.Stdin)
    input, _ := reader.ReadString("\n")
   fmt.Println("Thanks for rating: ", input)

   numberRate, err := strconv.ParseFloat(strings.trimSpace(input), 64)

   if err != nil {
	fmt.Println(err)
   } else {
	fmt.Println("Added one to numberRate: ", numberRate+1)
   }
   
}
