package models

type Libro struct {
	titulo string
	autor  string
	ano    int
}

// Constructor
func NuevoLibro(titulo string, autor string, ano int) Libro {
	return Libro{titulo: titulo, autor: autor, ano: ano}
}

// Getters (Encapsulación)
func (l Libro) GetTitulo() string {
	return l.titulo
}

func (l Libro) GetAutor() string {
	return l.autor
}

func (l Libro) GetAno() int {
	return l.ano
}
