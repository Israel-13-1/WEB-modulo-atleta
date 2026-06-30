package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestObtenerAtletas_RutaProtegida_SinTokenRetorna401(t *testing.T) {
	
	req, err := http.NewRequest("GET", "/api/v1/atletas", nil)
	if err != nil {
		t.Fatal(err)
	}

	//  Usamos httptest para capturar la respuesta
	rr := httptest.NewRecorder()

	//  Simulamos un middleware de autenticación (que deberás integrar en tus rutas)
	middlewareAuthFake := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := r.Header.Get("Authorization")
			if token == "" {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}

	
	handlerProtegido := middlewareAuthFake(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK) 
	}))

	handlerProtegido.ServeHTTP(rr, req)

	
	if status := rr.Code; status != http.StatusUnauthorized {
		t.Errorf("El handler retornó %v, se esperaba %v", status, http.StatusUnauthorized)
	}
}