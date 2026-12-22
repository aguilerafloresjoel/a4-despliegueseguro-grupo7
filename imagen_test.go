package main

import (
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestImagenPNG comprueba que la función imagen entrega un PNG que se puede leer.
func TestImagenPNG(t *testing.T) {
	// Simulamos la petición que hace el navegador al encontrar la etiqueta <img>.
	peticion := httptest.NewRequest(http.MethodGet, "/estatico/imagen_a4.png", nil)
	respuesta := httptest.NewRecorder()
	imagen(respuesta, peticion)

	if respuesta.Code != http.StatusOK {
		t.Fatalf("Se esperaba HTTP 200 al solicitar la imagen y se obtuvo %d", respuesta.Code)
	}

	if tipo := respuesta.Header().Get("Content-Type"); tipo != "image/png" {
		t.Fatalf("Se esperaba una imagen de tipo image/png y se recibió %q", tipo)
	}

	// Un archivo puede llamarse .png y estar dañado. Intentamos leer la imagen completa.
	if _, err := png.Decode(respuesta.Body); err != nil {
		t.Fatalf("No se pudo leer la respuesta como imagen PNG: %v", err)
	}
}
