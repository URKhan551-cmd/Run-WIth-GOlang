// Go puts variable & function name first then second TYPE from left to right read
x int  // x is an integer
p *int  // p is a pointer to an integer.

a[3]int  // a is an Array of 3 integer

func(int, int) int // this is a function taking two parameters both are integer and output is also an integer.

fp func(func(int, int) int, int) int 
// fp is a variable 
// func(...) function takes two parameters.
// first Parameter is a function whise taking two parameters  and return an int    func(int, int) int
// second parameter is also an int
// as a whole function return integer.    int
// fp holds an int at the end .

// CODE
// 1 shared-Type : putting types at the last lets you group parameters cleanly
(x, y int)  // now both are int 

// 2 Predictable-Type-Inference::  
var x int = 5
var x = 5
x := 5
// all of thesee are possible 

// 3: Natural-Slice-and-Map Reading:   complex nested types stay Readable without parenthesis.
[]*int //  reads left to right "a slice of pointer to int"

map[string][]int   // a map with string keys and slice of integer as values

