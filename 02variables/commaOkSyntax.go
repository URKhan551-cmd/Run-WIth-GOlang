// how to get inout from the user in Go
// we will use some packages in Go standard library where go.dev.com we can search there (bufio);
// we will use bufio which is mostly use in reading or getting input through keyboard and mouse and printer many more external pieces or devices.
// we have Reader how to use and it will give us two possible state data or error. 

// here bufio and os are libraries where we get capital letter methods which means they are public. standard input Stdin
package main

import {
"fmt"
}

func main(){
  welcome := "Welcome to user input."
  fmt.Println(welcome)

  reader := bufio.NewReader(os.Stdin)
  fmt.Println("enter the rating for our code:")
  // comma ok, or err syntax we will keeep the return value from reader inside a variable if its a data or err we dont know so we 
  // proudly use comma syntax.
  
  // input, _ := reader.ReadString('\n')
  input, err := reader.ReadString('\n')  // read until or unless next line appears.
  fmt.Println("Thank you for review:", input)   
  fmt.Printf("Typeof this review is  %T", input)  // string
}

// go run main.go    command to run 
// user will receive an input space in terminal user can write his words.
// after submitting review we will see in terminal output
// Thanks you for review: 6 or whatever user write. it will just padste it with thansk message.
//  the type of input or rating is "string".

// comma ok  syntax we mostly use as try/catch type when things going well or things goes wrong keep it in err or _
