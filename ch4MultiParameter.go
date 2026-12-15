// Multipe parameters:
// multiple parameters are of the same type and next to each other in func signature, the type only needs to be declared after last argument.

 func addToDB(hp, damage int) {}  // here both hp and damage are integers.
func addToSR(hp, damage int, name string){} // here both hp and damage are int and name has string type.
func addToFS(hp, damage int, name string, level int){}


// Order Matters
// if you reorder the parameters to hp, damage, level int, name string we can group three integers all together under a single decleration
