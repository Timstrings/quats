package piscine

import "fmt"

func QuadC(x, y int) {
	// logic for when it is not a positive number
	if x <= 0 || y <= 0 {
		return //
	}

	// for the top horizontal line logic
	if x == 1 {
		fmt.Println("A")
	} else {
		fmt.Print("A")
		for i := 0; i < x-2; i++ {
			fmt.Print("B")
		}
		fmt.Println("A")
	}
	// for the vertical line logic
	for row := 0; row < y-2; row++ {
		if x == 1 {
			fmt.Println("B")
		} else {
			fmt.Print("B")
			for i := 0; i < x-2; i++ {
				fmt.Print(" ")
			}
			fmt.Println("B")
		}
	}

	// for the bottom horizontal line logic
	if y > 1 {
		if x == 1 {
			fmt.Println("C")
		} else {
			fmt.Print("C")
			for i := 0; i < x-2; i++ {
				fmt.Print("B")
			}
			fmt.Println("C")
		}
	}
}
