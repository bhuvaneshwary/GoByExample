package main

import (
    "fmt"
    "math"
)

func main(){

	const number = 19
	fmt.Println(number)
	fmt.Println(math.Sin(number))

	sine := math.Sin(float64(number)) 
	fmt.Println(sine)
}