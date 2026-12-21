package main

import "fmt"

func add(a, b int) int {
	return a + b
}

func swap(a string, b string) (string, string) {
	return b, a
}

func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

func main() {
	fmt.Println(add(1, 2))
	fmt.Println(swap("hello", "world"))
	fmt.Println(split(17))
}
