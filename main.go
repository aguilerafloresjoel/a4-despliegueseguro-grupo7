package main

import (
	"fmt"
	"html"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

// inicio muestra la página principal de la aplicación.
func inicio(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	pagina := `
		<!DOCTYPE html>
		<html lang="es">
		<head>
			<meta charset="UTF-8">
			<meta name="viewport" content="width=device-width, initial-scale=1.0">
			<title>Grupo 7 - Despliegue seguro</title>
		</head>
		<body style="font-family: Arial, sans-serif; text-align: center; padding: 30px;">
			<h1>Aplicación web en Go - Grupo 7</h1>
			<h2>Actividad 4: Implementación del sistema de despliegue seguro</h2>
			<p><strong>Entorno:</strong> {{entorno}} · <strong>Versión:</strong> {{version}}</p>

			<p>
				Aplicación desarrollada para comprobar el funcionamiento
				de un sistema de integración y despliegue continuo.
			</p>

			<img
				src="/estatico/imagen_a4.png"
				alt="Imagen del Grupo 7"
				style="max-width: 90%; height: auto; border-radius: 12px;"
			>

			<p>Estado de la aplicación:
				<a href="/salud">Comprobar funcionamiento</a>
			</p>
		</body>
		</html>
	`
	entorno, version := os.Getenv("ENTORNO"), os.Getenv("VERSION")
	if entorno == "" {
		entorno = "local"
	}
	if version == "" {
		version = "desarrollo"
	}
	fmt.Fprint(w, strings.NewReplacer("{{entorno}}", html.EscapeString(entorno), "{{version}}", html.EscapeString(version)).Replace(pagina))
}

// salud permite comprobar si la aplicación está funcionando.
func salud(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, "Correcto: la aplicación está funcionando")
}

// imagen muestra el archivo PNG almacenado en la carpeta estatico.
func imagen(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "estatico/imagen_a4.png")
}

// Guarda el código de respuesta sin registrar IP, parámetros ni cabeceras.
type salidaHTTP struct {
	http.ResponseWriter
	estado int
}

func (s *salidaHTTP) WriteHeader(c int) {
	if s.estado == 0 {
		s.estado = c
		s.ResponseWriter.WriteHeader(c)
	}
}
func (s *salidaHTTP) Write(b []byte) (int, error) {
	if s.estado == 0 {
		s.WriteHeader(http.StatusOK)
	}
	return s.ResponseWriter.Write(b)
}
func registrar(mux *http.ServeMux, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		salida := &salidaHTTP{ResponseWriter: w}
		ruta := r.URL.Path
		switch ruta {
		case "/", "/salud", "/estatico/imagen_a4.png":
		default:
			ruta = "otra"
		}
		mux.ServeHTTP(salida, r)
		if salida.estado == 0 {
			salida.estado = http.StatusOK
		}
		log.Info("http", "ruta", ruta, "estado", salida.estado, "duracion_us", time.Since(inicio).Microseconds(), "version", os.Getenv("VERSION"), "entorno", os.Getenv("ENTORNO"))
	})
}
func main() {
	// Configuramos las rutas de la aplicación.
	servidorRutas := http.NewServeMux()

	servidorRutas.HandleFunc("/", inicio)
	servidorRutas.HandleFunc("/salud", salud)
	servidorRutas.HandleFunc("/estatico/imagen_a4.png", imagen)

	// Configuramos los registros del sistema en formato JSON.
	registrador := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Obtenemos el puerto desde una variable de entorno.
	puerto := os.Getenv("PUERTO")

	// Si no se ha configurado, utilizamos el puerto 18080.
	if puerto == "" {
		puerto = "18080"
	}

	// Limitamos inicialmente el acceso al propio servidor.
	direccion := "127.0.0.1:" + puerto

	// Configuramos el servidor HTTP.
	servidor := &http.Server{
		Addr:              direccion,
		Handler:           registrar(servidorRutas, registrador),
		ReadHeaderTimeout: 5 * time.Second,
	}

	registrador.Info("Servidor iniciado correctamente", "direccion", direccion)

	// Iniciamos el servidor y registramos posibles errores.
	if err := servidor.ListenAndServe(); err != nil {
		registrador.Error("Error al iniciar el servidor", "error", err)
		os.Exit(1)
	}
}
