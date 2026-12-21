package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("My favorite number is", rand.Intn(10))
	fmt.Println("Current time:", time.Now())
	fmt.Println("Sqrt of 7 is:", math.Sqrt(7))
	fmt.Println("Pi is:", math.Pi)
}
