package main

import "fmt"

func QuadC(x, y int) {
	if x > 0 && y > 0 {
		fmt.Print("A")
	if x > 1 {
	 for i:=0; i < x - 2; i++ {
		fmt.Print("B")
	}
		fmt.Println("A")
	}else {
		fmt.Println()
	}
	
		for i:=0; i < y-2; i++ {
			fmt.Print("B")
		if x > 1 {
			for k:=0; k < x-2; k++{
				fmt.Print(" ")
			}
			fmt.Println("B")} else 
			{fmt.Println()}
		}
			if y > 1 {
				fmt.Print("A")
			if x > 1 {
				for i:=0; i < x-2; i++{
					fmt.Print("B")
				}
				fmt.Println("A")
			}else{fmt.Println()}
			}
	}
}
func main() {
	QuadC(1, 5)
}