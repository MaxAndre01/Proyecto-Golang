package main
import "fmt"

func main() {
    producto := "Café"
    precio := 2.50
    stock := 8

    // Combinando todo: Texto, decimales fijos y relleno de ceros
    fmt.Printf("Item: %-8s | Precio: $%.2f | ID: %04d\n", producto, precio, stock)
    // Salida: Item: Café     | Precio: $2.50 | ID: 0008

    
}

func generarRecibo(producto string, cantidad int, precio float64) {
    // %s para texto, %d para enteros, %.2f para dinero
    fmt.Printf("Producto: %s\n", producto)
    fmt.Printf("Cantidad: %d unidades\n", cantidad)
    fmt.Printf("Precio total: $%.2f\n", precio)
}
