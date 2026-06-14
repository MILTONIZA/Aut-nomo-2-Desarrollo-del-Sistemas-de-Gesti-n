package main

import (
	"fmt"
	"proyecto-libros/models"
	"proyecto-libros/services"
)

func main() {

	// Inicializar servicio
	servicio := services.LibroService{}

	// Crear libros
	libro1 := models.NuevoLibro("Go Básico", "Juan Pérez", 2024)
	libro2 := models.NuevoLibro("Estructuras de Datos", "Ana López", 2023)

	// Agregar libros
	servicio.Agregar(libro1)
	servicio.Agregar(libro2)

	// Listar libros
	fmt.Println("Lista de libros:")
	for _, libro := range servicio.Listar() {
		fmt.Println(libro.GetTitulo(), "-", libro.GetAutor())
	}

	// Buscar libro
	libro, err := servicio.Buscar("Go Básico")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Encontrado:", libro.GetTitulo())
	}

	// Eliminar libro
	err = servicio.Eliminar("Go Básico")
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("Libros después de eliminar:")
	for _, libro := range servicio.Listar() {
		fmt.Println(libro.GetTitulo())
	}
}
