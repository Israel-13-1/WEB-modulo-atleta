package storage

import (
	"testing"
	"atletismo-api/internal/models"
	
	"github.com/glebarez/sqlite" 
	"gorm.io/gorm"
)

func TestGORM_CrearYBuscarAtleta_EnMemoria(t *testing.T) {
	// 1. Inicializamos GORM con SQLite en memoria (:memory:)
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Error al conectar a la BD en memoria: %v", err)
	}

	// 2. AutoMigrate de la entidad Atleta
	db.AutoMigrate(&models.Atleta{})

	// 3. Creamos el registro
	atletaPrueba := models.Atleta{Nombre: "Usain Bolt", Peso: 94.0}
	resultado := db.Create(&atletaPrueba)

	if resultado.Error != nil {
		t.Fatalf("Fallo al crear el atleta: %v", resultado.Error)
	}

	// 4. Verificamos que se puede listar/buscar y refleja el cambio
	var atletaRecuperado models.Atleta
	db.First(&atletaRecuperado, atletaPrueba.ID)

	if atletaRecuperado.Nombre != "Usain Bolt" {
		t.Errorf("Se esperaba el nombre 'Usain Bolt', se obtuvo '%s'", atletaRecuperado.Nombre)
	}
}