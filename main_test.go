package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Comprueba que la página principal responde correctamente
// y contiene la imagen del grupo.
func TestPaginaPrincipal(t *testing.T) {
	peticion := httptest.NewRequest(http.MethodGet, "/", nil)
	respuesta := httptest.NewRecorder()

	inicio(respuesta, peticion)

	if respuesta.Code != http.StatusOK {
		t.Errorf("Se esperaba el código 200, pero se obtuvo %d", respuesta.Code)
	}

	contenido := respuesta.Body.String()

	if !strings.Contains(contenido, "Grupo 7") {
		t.Error("La página principal no muestra el nombre del grupo")
	}

	if !strings.Contains(contenido, "/estatico/imagen_a4.png") {
		t.Error("La página principal no contiene la ruta de la imagen")
	}
}

// Comprueba que la ruta de salud devuelve una respuesta correcta.
func TestEstadoAplicacion(t *testing.T) {
	peticion := httptest.NewRequest(http.MethodGet, "/salud", nil)
	respuesta := httptest.NewRecorder()

	salud(respuesta, peticion)

	if respuesta.Code != http.StatusOK {
		t.Errorf("Se esperaba el código 200, pero se obtuvo %d", respuesta.Code)
	}

	if !strings.Contains(respuesta.Body.String(), "Correcto") {
		t.Error("La aplicación no ha devuelto el mensaje esperado")
	}
}
