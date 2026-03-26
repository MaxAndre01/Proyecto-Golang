package main

import "fmt"

func main() {
	// Usando switch para determinar el día de la semana
dia := 1

switch dia {
case 1:
    fmt.Println("Es Lunes")
case 2:
    fmt.Println("Es Martes")
case 3:
    fmt.Println("Es Miércoles")
default:
    fmt.Println("Día no válido")
}

edad := 18

switch {
case edad < 18:
    fmt.Println("Menor de edad")
case edad >= 18:
    fmt.Println("Adulto")
}

}

