// PASSING VARIABLE BY VALUE:
// variables in GO are passed by value except few data type, 
// pass by value mean that a variable is passed to a function, that function receives a copy of the variable.
// the function is unable to mutate the original data.

package main

import "fmt"

func monthlyBillIncrease(costPerSend, numLastMonth, numCurrentMonth, int) int {
  var lastMonthBill int
  var currentMonthBill int
  lastMonthBill = getMonthlyBill(costPerSend, numLastMonth)
  currentMonthBill = getMonthlyBill(costPerSend, numCurrentMonth)

  return currentMonthBill - lastMonthBill
}

func getMonthlyBill(costPerSend, messageSent int) int {
  return costPerSend * messageSent
}

func main(){
 fmt.Println(monthlyBillIncrease(2, 10, 15))  // prints - 10
 fmt.Println(monthlyBillIncrease(2, 15, 10)) // prints - 10
 fmt.Println(monthlyBillIncrease(5, 20, 20)) // prints - 0 
}

// pass by value where the data been duplicates into brand new seperate-box in memory...
// VERIFICATION BY OURSELVES:::
// in GO putting & in front of any variable prints ints memory loaction address RAM

package main

import "fmt"

func main(){
  x := 5
  fmt.Printf("In main Before:  value = %d,   address = %p\n", x, &x)  // value = 5,   address = 0xc000018098

  increment(x)

  fmt.Printf("In main After:   value = %d,   address = %p\n", x, &x)  // value = 6,   address  =0xc00000180b0
}

func increment(x int) {
  x++
  fmt.Printf("Inside increment:   value = %d,  address = %p\n", x, &x)  // value = 5,   address = 0xc000018098
}

// variable is x but still both been living in memeory at seperate places.
