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
