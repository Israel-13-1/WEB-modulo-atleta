package service

import (
	"errors"
	"atletismo-api/internal/models"
	"atletismo-api/internal/storage"
)

// AtletaService maneja la lógica de negocio de los atletas.
type AtletaService struct {
	repo storage.AtletaRepository
}

// NewAtletaService inyecta el repositorio en el servicio.
func NewAtletaService(repo storage.AtletaRepository) *AtletaService {
	return &AtletaService{repo: repo}
}

// CrearAtleta aplica las reglas de negocio y delega la creación al repositorio.
func (s *AtletaService) CrearAtleta(atleta *models.Atleta) error {
	// Regla de negocio real: El peso numérico no puede ser negativo o cero
	if atleta.Peso <= 0 {
		return errors.New("el peso del atleta debe ser estrictamente mayor a 0")
	}

	// Si pasa la validación, lo enviamos a la capa de persistencia (GORM)
	return s.repo.Crear(atleta)
}