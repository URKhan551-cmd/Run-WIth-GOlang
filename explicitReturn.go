// • All Slots Must Match: Even when return values are named in the signature, an explicit return must supply every return value in exact order (return a, b, c).
// • Unreachable Code Trap: Look closely at the first snippet in your lesson prompt:go
func getCoords2() (x, y int) {
    return
    return x, y // Go compiler error: unreachable code
}
// If you ever see a bare return sitting above return x, y, deleting that extra bare return fixes the unreachable code error so return x, y actually executes.

// Even though a function has named return values, we can still explicitly return values if we want to.

func getCoords3() (x, y int) {
	return
	return x, y // this is explicit
}
// remove the first return 
// Using this explicit pattern we can even overwrite the return values:

func getCoords4() (x, y int) {
    return 5, 6 // this is explicit, x and y are NOT returned
}


// Otherwise, if we want to return the values defined in the function signature we can just use a naked return (blank return):

func getCoords5() (x, y int) {
    return // implicitly returns x and y
}


func getCoords6()(x, y int){
  return x
}
// wrong compilation time error will come here we are just returned one value byt 
// in signature we defined two values we must return two otherwise error 
