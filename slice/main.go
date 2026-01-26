package main

import "fmt"

func main() {
	fmt.Println("=== 基础删除测试 ===")
	num := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Printf("原始: %v (len=%d, cap=%d)\n", num, len(num), cap(num))

	newNum, _ := Delete(num, 8)
	fmt.Printf("Delete删除后: %v (len=%d, cap=%d)\n\n", newNum, len(newNum), cap(newNum))

	highNum, _ := HighPerformanceDelete(num, 0)
	fmt.Printf("HighPerformanceDelete删除后: %v (len=%d, cap=%d)\n\n", highNum, len(highNum), cap(highNum))

	fmt.Println("=== 缩容机制测试 ===")
	ShrinkTest()
}
