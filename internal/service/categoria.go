package service

import (
	"cafeteria-uleam-api/internal/models"
	"cafeteria-uleam-api/internal/storage"
	"strings"
)

type CategoriaService struct {
	repo storage.CategoriaRepository
}

func NuevoCategoriaService(repo storage.CategoriaRepository) *CategoriaService {
	return &CategoriaService{repo: repo}
}

func (s *CategoriaService) Listar() []models.Categoria {
	return s.repo.ListarCategorias()
}

func (s *CategoriaService) Obtener(id int) (models.Categoria, error) {
	c, ok := s.repo.BuscarCategoriaPorID(id)
	if !ok {
		return models.Categoria{}, ErrNoEncontrado
	}
	return c, nil
}

func (s *CategoriaService) Crear(c models.Categoria) (models.Categoria, error) {
	if err := validacionCategoria(c); err != nil {
		return models.Categoria{}, err
	}
	return s.repo.CrearCategoria(c), nil
}

func (s *CategoriaService) Actualizar(id int, c models.Categoria) (models.Categoria, error) {
	if err := validacionCategoria(c); err != nil {
		return models.Categoria{}, err
	}
	actualizado, ok := s.repo.ActualizarCategoria(id, c)
	if !ok {
		return models.Categoria{}, ErrNoEncontrado
	}
	return actualizado, nil
}

func (s *CategoriaService) Borrar(id int) error {
	if !s.repo.BorrarCategoria(id) {
		return ErrNoEncontrado
	}
	return nil
}

func validacionCategoria(c models.Categoria) error {
	if strings.TrimSpace(c.Nombre) == "" {
		return ErrNombreVacio
	}
	return nil
}
