package main

import "fmt"


//Para crear un slice no necesitas decir cuántos elementos tendrá (a diferencia de un array).
func main() {
// Esto es un Slice (los corchetes están vacíos)
frutas := []string{"Manzana", "Pera", "Plátano"}

// También puedes añadir elementos con append
frutas = append(frutas, "Sandía")

numeros := make([]int, 3, 5) 
// Largo: 3 (tiene tres ceros ahora mismo)
// Capacidad: 5 (puede crecer hasta 5 antes de reubicarse)

nombres := []string{"Ana", "Beto", "Carla", "David"}

// Queremos de la posición 1 a la 2 (el final no se incluye)
parcial := nombres[1:3] // Resultado: ["Beto", "Carla"]

fmt.Println(frutas)
fmt.Println(numeros)
fmt.Println(parcial)
}
