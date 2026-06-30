package storage

import (
	"atletismo-api/internal/models"
	"gorm.io/gorm"
)

// AtletaRepository define los métodos que el servicio puede usar (útil para el Mock).
type AtletaRepository interface {
	Crear(atleta *models.Atleta) error
}

// atletaRepository es la implementación real con GORM.
type atletaRepository struct {
	db *gorm.DB
}

// NewAtletaRepository inicializa el repositorio con la conexión a la base de datos.
func NewAtletaRepository(db *gorm.DB) AtletaRepository {
	return &atletaRepository{db: db}
}

// Crear guarda un nuevo atleta en la base de datos SQLite.
func (r *atletaRepository) Crear(atleta *models.Atleta) error {
	return r.db.Create(atleta).Error
}