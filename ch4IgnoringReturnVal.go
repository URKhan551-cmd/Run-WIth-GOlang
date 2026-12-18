// A function can return a value but we as explicitly dont want or dont care about that value we wana ignore this return value by _underscore.
// undersore _ or blank identifier.   write-only  placeholder

func getPoint(x, y int) {
  return 4, 5
}

// ignore y value
x, _ := getPoint()
// underhood it returns two value x, y but we just capture the x, 
// Go compiler will return an error. if i have any unused variable decleration in my code. no need to ignore i dont have intention to use.

_, y := getPoint(x, y)
// it will discard  first x value ignore it no need.


_, _, radius := getCircle() 
// this func returns 3 values but we just need to get the radius of it not all returns.

_, _ := getPoint()
// ignore all returns value from the func .


package main

func getProduct(tier string) string{
  quantityMsg, priceMsg, _ := getProductInfo(tier)
  return "You get" + quantityMsg + " for " + priceMsg + "." 
}

func getProductInfo(tier string) (string, string, string) {
  if tier == "basic" {
    return "100 text per month", "30$ per month", "Popular"
  } else if tier == "premium" {
    return "500 text per month", "$60 per month", "bast value"
  } else if == "enterprise" {
    return "unlimited text per month", "$100 per month", "customizable"
  } else {
    return "", "", ""
  }
}

 // i ahve been getting three returns strings from the function but i have been using just two in getProduct func
// so then why would i get the desccription if i dont used it so use _ to ignore it there no need. use _
