package piscine

import "fmt"

func QuadA(x, y int) {
	// checks if the rectangle has printable length
	if x <= 0 || y <= 0 {
		return //
	}
	// this prints the first row of the rectangle
	if x == 1 {
		fmt.Println("o")
	} else {
		fmt.Print("o")
		for i := 0; i < x-2; i++ {
			fmt.Print("-")
		}
		fmt.Println("o")
	}

	// this checks the hieght of the rectangle and prints accordingly

	for row := 0; row < y-2; row++ {
		if x == 1 {
			fmt.Println("|")
		} else {
			fmt.Print("|")
			for i := 0; i < x-2; i++ {
				fmt.Print(" ")
			}
			fmt.Println("|")
		}
	}

	// check for the bottom of the rectangle

	if y > 1 {
		if x == 1 {
			fmt.Print("o")
		} else {
			fmt.Print("o")
			for i := 0; i < x-2; i++ {
				fmt.Print("-")
			}
			fmt.Println("o")
		}
	}
}
