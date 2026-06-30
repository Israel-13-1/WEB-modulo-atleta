package main

import (
	"log"
	"net/http"

	"atletismo-api/internal/handlers"
	"atletismo-api/internal/models"
	"atletismo-api/internal/service"
	"atletismo-api/internal/storage"

	"github.com/go-chi/chi/v5"
	"github.com/glebarez/sqlite" 
	"gorm.io/gorm"
)

func main() {
	// 1. Conectar a SQLite y migrar
	db, err := gorm.Open(sqlite.Open("atletismo.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Error al conectar a la base de datos: %v", err)
	}
	db.AutoMigrate(&models.Atleta{})

	// 2. Inyectar dependencias (Capas)
	repo := storage.NewAtletaRepository(db)
	svc := service.NewAtletaService(repo)
	handler := handlers.NewAtletaHandler(svc)

	// 3. Configurar router
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/atletas", handler.CrearAtleta)
	})

	log.Println("Servidor escuchando en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}