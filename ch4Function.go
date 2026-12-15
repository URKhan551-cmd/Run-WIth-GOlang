// functions in  Go can take zero or more parametrs with type explicitly defined.
// func sub(x int, y int) int    SIGNATURE of function
// in GO where i defined a function does not matter just call it inside a main function.


// func sub(x int, y int) int {
//  return x-y
// }

package main

import "fmt"

func concat(s1 string, s2 string) string {
  return s1 + s2
}

func main(){
  test("lane,", " happy birthday!")
  test("Zuck,", " hope that metaverse things workls out")
  test("Go,", " is Fantastic")
}

func test(s1 string, s2 string) {
  fmt.Println(concat(s1, s2))
}

