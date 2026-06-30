package models

import "time"

// Atleta representa la entidad principal adaptada para GORM sin romper la memoria.
type Atleta struct {
	ID                  uint      `json:"id" gorm:"primaryKey"`
	Nombre              string    `json:"nombre" gorm:"not null"`
	MetodologiaObjetivo string    `json:"metodologia_objetivo"`
	Peso                float64   `json:"peso"`
	CoachID             uint      `json:"coach_id"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}