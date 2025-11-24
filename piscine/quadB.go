package piscine

import "fmt"

func QuadB(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	if y >= 1 {
		fmt.Print("/")
		for i := 0; i < x-2; i++ {
			fmt.Print("*")
		}
		if x > 1 {
			fmt.Print("\\")
		}
		fmt.Println()
	}

	for j := 0; j < y-2; j++ {
		fmt.Print("*")
		for i := 0; i < x-2; i++ {
			fmt.Print(" ")
		}
		if x > 1 {
			fmt.Print("*")
		}
		fmt.Println()
	}

	if y > 1 {
		fmt.Print("\\")
		for i := 0; i < x-2; i++ {
			fmt.Print("*")
		}
		if x > 1 {
			fmt.Print("/")
		}
		fmt.Println()
	}
}
