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
