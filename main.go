
package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
)

func inicio(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	fmt.Fprint(w, `
		<!DOCTYPE html>
		<html lang="es">
		<head>
			<meta charset="UTF-8">
			<title>Grupo 7 - A4 DevSecOps</title>
		</head>
		<body>
			<h1>Aplicación Go - Grupo 7</h1>
			<p>Implementación de un despliegue seguro.</p>
			<img src="/static/logo.png" alt="Logo del Grupo 7">
		</body>
		</html>
	`)
}

func salud(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, "OK")
}

func imagen(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "static/logo.png")
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", inicio)
	mux.HandleFunc("/healthz", salud)
	mux.HandleFunc("/static/logo.png", imagen)

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	servidor := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Info("Servidor iniciado", "puerto", 8080)

	if err := servidor.ListenAndServe(); err != nil {
		logger.Error("Error del servidor", "error", err)
		os.Exit(1)
	}
}
