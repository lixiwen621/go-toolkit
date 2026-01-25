package main

import "fmt"

func main() {
	num := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println(num)
	newNum, _ := Deletes(num, 8)
	fmt.Println(newNum)
}
