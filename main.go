package main

import (
	"fmt"
	"time"
)

type InformacionProducto interface {
	MostrarInfo() string
}

type ProductoBase struct {
	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}

func (p ProductoBase) MostrarInfo() string {
	return fmt.Sprintf(
		"ID: %d | Nombre: %s | Precio: $%.2f | Cantidad: %d",
		p.ID, p.Nombre, p.Precio, p.Cantidad,
	)
}

type Electronico struct {
	ProductoBase
	GarantiaMeses int
}

func NuevoProductoElectronico(id int, nombre string, precio float64, cantidad int, garantia int) Electronico {
	return Electronico{
		ProductoBase: ProductoBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cantidad,
		},
		GarantiaMeses: garantia,
	}
}

func (e Electronico) MostrarInfo() string {
	return fmt.Sprintf(
		"%s | Tipo: Electrónico | Garantía: %d meses",
		e.ProductoBase.MostrarInfo(),
		e.GarantiaMeses,
	)
}

type Alimento struct {
	ProductoBase
	FechaExpiracion string
}

func NuevoProductoAlimento(id int, nombre string, precio float64, cantidad int, fechaExp string) Alimento {
	return Alimento{
		ProductoBase: ProductoBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cantidad,
		},
		FechaExpiracion: fechaExp,
	}
}

func (a Alimento) MostrarInfo() string {

	fecha, err := time.ParseInLocation("02/01/2006", a.FechaExpiracion, time.Local)

	hoy := time.Now()
	hoy = time.Date(hoy.Year(), hoy.Month(), hoy.Day(), 0, 0, 0, 0, time.Local)

	if err != nil {
		return fmt.Sprintf(
			"%s | Tipo: Alimento | Fecha de expiración: %s | Fecha inválida",
			a.ProductoBase.MostrarInfo(),
			a.FechaExpiracion,
		)
	}

	dias := int(fecha.Sub(hoy).Hours() / 24)

	var estado string

	if dias < 0 {
		estado = fmt.Sprintf("VENCIDO hace %d días", -dias)
	} else if dias == 0 {
		estado = "VENCE HOY"
	} else {
		estado = fmt.Sprintf("Vigente (faltan %d días)", dias)
	}

	return fmt.Sprintf(
		"%s | Tipo: Alimento | Fecha de expiración: %s | Estado: %s",
		a.ProductoBase.MostrarInfo(),
		a.FechaExpiracion,
		estado,
	)
}

type Inventario struct {
	Productos []InformacionProducto
}

func (i *Inventario) AgregarProducto(p InformacionProducto) {
	i.Productos = append(i.Productos, p)
	fmt.Println("Producto agregado correctamente.")
}

func (i Inventario) ListarProductos() {

	fmt.Println("\n========== LISTA DE INVENTARIO ==========")

	if len(i.Productos) == 0 {
		fmt.Println("El inventario está vacío.")
		return
	}

	for indice, producto := range i.Productos {
		fmt.Printf("\nProducto %d:\n", indice+1)
		fmt.Println(producto.MostrarInfo())
	}

	fmt.Println("\n=========================================")
}

func main() {

	inventario := Inventario{}

	laptop := NuevoProductoElectronico(
		1, "Laptop HP", 850.50, 10, 24,
	)

	celular := NuevoProductoElectronico(
		2, "Samsung Galaxy", 450.00, 15, 12,
	)

	leche := NuevoProductoAlimento(
		3, "Leche", 1.25, 50, "30/12/2026",
	)

	pan := NuevoProductoAlimento(
		4, "Pan integral", 2.50, 20, "28/11/2026",
	)

	inventario.AgregarProducto(laptop)
	inventario.AgregarProducto(celular)
	inventario.AgregarProducto(leche)
	inventario.AgregarProducto(pan)

	inventario.ListarProductos()
}
