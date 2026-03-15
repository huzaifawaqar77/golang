package main

import "fmt"

func main(){
	// we use the & operator to get the memory address of a certain variable or value in memory
	// we use the * operator to return the value stored at a certain memory address
	// These two are kind of opposite to each other if you think about it
	x := 5 // this will store the value 5 in the variable x at some memory location in your RAM.
	y := &x // we are getting the memory address of x and storing it in the variable y

	fmt.Println(x) // this will print the value of x which is 5
	fmt.Println(y) // this will print the memory address of x which is stored in the variable y
	fmt.Println(*y) // this will print the value stored at the memory address stored in y which is 5
	fmt.Println("The memory address of x is ", &x, " and the value stored at that memory address is ", *y)
}