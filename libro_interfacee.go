package interfaces

import "proyecto-libros/models"

type LibroInterface interface {
	Agregar(libro models.Libro) error
	Listar() []models.Libro
	Buscar(titulo string) (models.Libro, error)
	Eliminar(titulo string) error
}
