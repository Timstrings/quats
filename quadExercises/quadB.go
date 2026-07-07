package piscine

import "fmt"

func QuadB(x, y int) {
	// logic for when it is not a positive number
	if x <= 0 || y <= 0 {
		return //
	}

	// for the top horizontal line logic
	if x == 1 {
		fmt.Println("/")
	} else {
		fmt.Print("/")
		for i := 0; i < x-2; i++ {
			fmt.Print("*")
		}
		fmt.Println("\\")
	}
	// for the vertical line logic
	for row := 0; row < y-2; row++ {
		if x == 1 {
			fmt.Println("*")
		} else {
			fmt.Print("*")
			for i := 0; i < x-2; i++ {
				fmt.Print(" ")
			}
			fmt.Println("*")
		}
	}

	// for the bottom horizontal line logic
	if y > 1 {
		if x == 1 {
			fmt.Println("\\")
		} else {
			fmt.Print("\\")
			for i := 0; i < x-2; i++ {
				fmt.Print("*")
			}
			fmt.Println("/")
		}
	}
}
