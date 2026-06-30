package service

import (

	"testing"
	"atletismo-api/internal/models"
)

// 1. Creamos el Mock del Repositorio
type MockAtletaRepository struct {
	AtletaGuardado *models.Atleta
	ErrorSimulado  error
}

func (m *MockAtletaRepository) Crear(atleta *models.Atleta) error {
	if m.ErrorSimulado != nil {
		return m.ErrorSimulado
	}
	m.AtletaGuardado = atleta
	return nil
}

// 2. El Test de la Regla de Negocio
func TestCrearAtleta_FallaPorPesoInvalido(t *testing.T) {
	mockRepo := &MockAtletaRepository{}

	service := NewAtletaService(mockRepo)

	atletaInvalido := &models.Atleta{
		Nombre: "Juan",
		Peso:   -5.0, 
	}

	err := service.CrearAtleta(atletaInvalido)

	
	if err == nil {
		t.Errorf("Se esperaba un error por peso inválido, pero dio nil")
	}
	if mockRepo.AtletaGuardado != nil {
		t.Errorf("El atleta no debió llegar al repositorio")
	}
}