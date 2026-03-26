package main

import "fmt"

func main() {
    // 1. Aprendiste ARRAYS: Guardamos el stock de 3 productos
    // [0] = Manzanas, [1] = Peras, [2] = Bananos
    var inventario [3]int
    inventario[0] = 5  // Tenemos 5 manzanas
    inventario[1] = 0  // No hay peras
    inventario[2] = 10 // Tenemos 10 bananos

    // 2. Aprendiste OPERADORES DE COMPARACIÓN Y LÓGICOS
    // Vamos a revisar el producto en la posición 0 (Manzanas)
    productoID := 0
    cantidadActual := inventario[productoID]

    fmt.Println("Revisando producto...")

    // 3. Aprendiste CONDICIONALES
    if cantidadActual > 0 && cantidadActual <= 5 {
        fmt.Println("¡Atención! Quedan pocas unidades.")
        
        // 4. Aprendiste OPERADORES DE ASIGNACIÓN
        // Simulamos que compramos 10 más para reponer
        inventario[productoID] += 10
        fmt.Println("Stock repuesto. Ahora tienes:", inventario[productoID])

    } else if cantidadActual == 0 {
        fmt.Println("Error: Producto agotado.")
    } else {
        fmt.Println("Stock saludable.")
    }

    // 5. Aprendiste OPERADORES ARITMÉTICOS
    // Si vendemos una manzana:
    totalDespuesDeVenta := inventario[0] - 1
    fmt.Println("Si vendes una, te quedarán:", totalDespuesDeVenta)
}