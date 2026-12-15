package main

import "fmt"
import "rsc.io/quote/v4"

func main() {
	fmt.Println("Hello there")
	fmt.Println(quote.Go())
	fmt.Println(quote.Glass())
	fmt.Println(quote.Opt())
	fmt.Println(quote.Hello())
}