// That just means you can treat a function exactly like you treat an int or a string:

// Assign it to a variable
// Pass it as an argument to another function
// Return it from another function
//'Store it in a slice, map, or struct
// Your aggregate example is a perfect introduction to higher-order functions — a 
// function that takes another function as an argument.

func add(x, y int) int {
    return x + y
}

func mul(x, y int) int {
    return x * y
}

func aggregate(a, b, c int, arithmetic func(int, int) int) int {
    firstResult := arithmetic(a, b)
    secondResult := arithmetic(firstResult, c)
    return secondResult
}
sum := aggregate(2, 3, 4, add)
// 1. firstResult = add(2, 3) = 5
// 2. secondResult = add(5, 4) = 9

product := aggregate(2, 3, 4, mul)
// 1. firstResult = mul(2, 3) = 6
// 2. secondResult = mul(6, 4) = 24

// Assigning Functions to Variables
// You don't have to pass add directly. You can store it first:
func main() {
    var op func(int, int) int

    op = add
    fmt.Println(op(10, 5)) // 15

    op = mul
    fmt.Println(op(10, 5)) // 50
}

// here op is a variable its value is function


// Anonymous Functions (Function Literals)
// You don't even need a named function. You can create one on the spot:
func main() {
    // Subtract
    diff := aggregate(10, 3, 2, func(x, y int) int {
        return x - y
    })
    fmt.Println(diff) // (10 - 3) - 2 = 5

    // Max
    max := aggregate(2, 9, 4, func(x, y int) int {
        if x > y {
            return x
        }
        return y
    })
    fmt.Println(max) // 9
}
