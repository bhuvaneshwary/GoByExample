package main

import "fmt"

func main(){
	var age int = 18
	if age < 18 {
		fmt.Println("you are not eligible to vote")
	}else if age == 18 {
		fmt.Println("get a voterID")
	}else {
		fmt.Println("you can vote")
	}
}