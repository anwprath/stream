package main

import (
	"fmt"

	"github.com/anwprath/stream"
)

func main() {
	squares := stream.ToStream([]int{1, 2, 3, 4}).
		Filter(func(n int) bool { return n%2 == 0 }).
		Map(func(n int) int { return n * n }).
		Collect()
	fmt.Println(squares)
}
