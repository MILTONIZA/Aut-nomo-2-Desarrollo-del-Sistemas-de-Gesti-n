package services

import (
	"errors"
	"proyecto-libros/models"
)

type LibroService struct {
	libros []models.Libro
}

// Agregar libro
func (s *LibroService) Agregar(libro models.Libro) error {
	s.libros = append(s.libros, libro)
	return nil
}

// Listar libros
func (s *LibroService) Listar() []models.Libro {
	return s.libros
}

// Buscar libro
func (s *LibroService) Buscar(titulo string) (models.Libro, error) {
	for _, l := range s.libros {
		if l.GetTitulo() == titulo {
			return l, nil
		}
	}
	return models.Libro{}, errors.New("libro no encontrado")
}

// Eliminar libro
func (s *LibroService) Eliminar(titulo string) error {
	for i, l := range s.libros {
		if l.GetTitulo() == titulo {
			s.libros = append(s.libros[:i], s.libros[i+1:]...)
			return nil
		}
	}
	return errors.New("no se pudo eliminar el libro")
}
