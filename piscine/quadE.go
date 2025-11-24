package piscine

import "fmt"

func QuadE(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	fmt.Print("A")
	for i := 0; i < x-2; i++ {
		fmt.Print("B")
	}
	if x > 1 {
		fmt.Print("C")
	}
	fmt.Println()

	for j := 0; j < y-2; j++ {
		fmt.Print("B")
		for i := 0; i < x-2; i++ {
			fmt.Print(" ")
		}
		if x > 1 {
			fmt.Print("B")
		}
		fmt.Println()
	}

	if y > 1 {
		fmt.Print("C")
		for i := 0; i < x-2; i++ {
			fmt.Print("B")
		}
		if x > 1 {
			fmt.Print("A")
		}
		fmt.Println()
	}
}
