package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegistroHTTP(t *testing.T) {
	t.Setenv("ENTORNO", "produccion")
	t.Setenv("VERSION", "a4-prod-19")
	mux := http.NewServeMux()
	mux.HandleFunc("/", inicio)
	mux.HandleFunc("/salud", salud)
	mux.HandleFunc("/estatico/imagen_a4.png", imagen)
	for ruta, esperado := range map[string]int{"/": 200, "/salud": 200, "/estatico/imagen_a4.png": 200, "/inexistente": 404} {
		var b bytes.Buffer
		w := httptest.NewRecorder()
		registrar(mux, slog.New(slog.NewJSONHandler(&b, nil))).ServeHTTP(w, httptest.NewRequest("GET", ruta+"?dato=excluir", nil))
		var reg struct {
			Estado int
			Ruta   string
		}
		if json.Unmarshal(b.Bytes(), &reg) != nil || w.Code != esperado || reg.Estado != esperado || strings.Contains(b.String(), "excluir") {
			t.Fatalf("%s %d %s", ruta, w.Code, b.String())
		}
		if ruta == "/" && (!strings.Contains(w.Body.String(), "produccion") || !strings.Contains(w.Body.String(), "a4-prod-19")) {
			t.Fatal("Falta entorno o versión")
		}
	}
}
