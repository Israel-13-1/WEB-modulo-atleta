package handlers

import (
	"encoding/json"
	"net/http"
	"atletismo-api/internal/models"
	"atletismo-api/internal/service"
)

type AtletaHandler struct {
	service *service.AtletaService
}

func NewAtletaHandler(s *service.AtletaService) *AtletaHandler {
	return &AtletaHandler{service: s}
}

// CrearAtleta atiende POST /api/v1/atletas
func (h *AtletaHandler) CrearAtleta(w http.ResponseWriter, r *http.Request) {
	var atleta models.Atleta
	if err := json.NewDecoder(r.Body).Decode(&atleta); err != nil {
		ResponderError(w, http.StatusBadRequest, "Datos inválidos")
		return
	}

	if err := h.service.CrearAtleta(&atleta); err != nil {
		ResponderError(w, http.StatusBadRequest, err.Error())
		return
	}

	ResponderJSON(w, http.StatusCreated, atleta)
}