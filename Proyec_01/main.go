package main

import "fmt"

func main() {
	var Productos [1]int
	Productos[0] = 23
	Productos[1] = 50


	var TotalProducto int = 0

	if Productos[0] == 12 {
		fmt.Println("Te regalaremos 1 mas ")
		TotalProducto += 1


	}else{
		if Productos[1] > 50 {
			fmt.Println("Te quitaremos 5 productos")
			TotalProducto -= 5
	}
	}
}