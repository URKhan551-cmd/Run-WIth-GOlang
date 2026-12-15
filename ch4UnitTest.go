package main 

func getMonthlyPrice(tier string) int {
  switch tier {
    case "basic":
       return 10000
    case "premium":
       return 15000
    case "enterprise" :
       return 50000
    default:
       return 0
  }
}

func main(){
  getMonthlyPrice("basic")  // will return   10000
}
// converting to pennies:: multiply each dolar by 100 value by 100 (100 * 100 = 10000, 150 * 100 = 15000, 500*100 = 50000)
// so func return exact integers without floating-point rounding bugs

// Clean Switch cases : where we dont need to write break its automaticllay done.
// Handling Unknown Tiers: the default case catches any string other than  the explicitly defined one.

// the test runs in the main_test.go 




// main_test.go    file  for getMonthlyPrice()
package main
import (
  "fmt"
  "testing"
)

func Test(t *testing.T){
  type testCases Struct {
    tier   string
    expected int
  }

  tests := []testCases{
    {"basic", 10000},
    {"premium", 15000},
    {"enterprise", 50000},
    {"invalid", 0},
    {"", 0},
  }

  for _, test := range tests {
    output := getMonthlyprice(test.tier)

    if output != test.expected{
      t.Errorf(`-------------------------------------------- Inputs: (%v)
               Expecting: %v
               Actual: %v
               Fail`, test.tier, test.expected, output)
    } else {
      fmt.Printf(`----------------------------------------
                 Inputs: (%v)
                 Expecting: %v
                 Actual: %v
                 Pass`, test.tier, test.expected, output)
    }
  }
}

