package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

type Sobre struct {
	Nome        string   `json:"nome"`
	Cargo       string   `json:"cargo"`
	Tecnologias []string `json:"tecnologias"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/saude", func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		w.Header().Set("Content-type", "application/json")
		w.Write([]byte(`{"status": "ok"}`))
		log.Printf("%s %s levou %v", r.Method, r.URL.Path, time.Since(inicio))
	})

	mux.HandleFunc("GET /api/sobre", func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		sobre := Sobre{
			Nome:        "Daniel Ribeiro",
			Cargo:       "Estágio Backend",
			Tecnologias: []string{"GO", "HTTP", "GIT", "LINUX"},
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(sobre); err != nil {
			log.Println("Erro ao escrever no json", err)
		}
		log.Printf("%s %s levou %v", r.Method, r.URL.Path, time.Since(inicio))
	})

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		http.ServeFile(w, r, "public/index.html")
		log.Printf("%s %s levou %v", r.Method, r.URL.Path, time.Since(inicio))
	})

	porta := os.Getenv("PORTA")
	if porta == "" {
		porta = "8080"
	}

	log.Println("Servidor rodando em http://localhost:" + porta)
	log.Fatal(http.ListenAndServe(":"+porta, mux))
}
