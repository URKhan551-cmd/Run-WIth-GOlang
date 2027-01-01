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


// Closures: Functions That Remember
// A closure is an anonymous function that captures variables from around it:
func makeAdder(n int) func(int) int {
    return func(x int) int {
        return x + n
    }
}

func main() {
    add5 := makeAdder(5)
    add10 := makeAdder(10)

    fmt.Println(add5(3))  // 8
    fmt.Println(add10(3)) // 13
}

// makeAdder is a higher-order function in the other direction: it returns a function. Each returned function remembers its own n.

// A more practical example — a counter:

func makeCounter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

func main() {
    counter := makeCounter()
    fmt.Println(counter()) // 1
    fmt.Println(counter()) // 2
    fmt.Println(counter()) // 3
}
// count lives on even after makeCounter has finished, because the returned function still refers to it.


// A Map of Functions
// Because functions are values, you can put them in a map and pick one by name. This is a clean alternative to a long if/else or switch:
func main() {
    operations := map[string]func(int, int) int{
        "add":      add,
        "multiply": mul,
        "subtract": func(x, y int) int { return x - y },
    }

    opName := "multiply"
    result := operations[opName](6, 7)
    fmt.Println(result) // 42
}

// A More Real-World Example: Filtering
// Higher-order functions are great for reusable patterns like filtering, mapping, or retrying
func filter(numbers []int, keep func(int) bool) []int {
    var result []int
    for _, n := range numbers {
        if keep(n) {
            result = append(result, n)
        }
    }
    return result
}

func main() {
    nums := []int{1, 2, 3, 4, 5, 6}

    evens := filter(nums, func(n int) bool {
        return n%2 == 0
    })
    fmt.Println(evens) // [2 4 6]

    big := filter(nums, func(n int) bool {
        return n > 4
    })
    fmt.Println(big) // [5 6]
}

// filter handles the loop. You just supply the rule for what to keep.


// Think of it like this:

// Normal function: "Give me data, I'll do work."

// Higher-order function: "Give me data and the work to do, I'll do it in the right order."

// That's why aggregate is powerful. You wrote the "combine three numbers" logic once, and you can reuse it with add, mul, subtract, max, or any future function you invent — as long as it matches func(int, int) int.
