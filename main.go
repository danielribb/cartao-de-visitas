package main

import (
	"log"
	"net/http"
	"encoding/json"
)

type Sobre struct {
	Nome string `json:"nome"`
	Cargo string `json:"cargo"`
	Tecnologias []string `json:"tecnologias"`
}

func main(){
	mux := http.NewServeMux();

	mux.HandleFunc("GET /api/saude", func(w http.ResponseWriter, r *http.Request){
		w.Header().Set("Content-type", "application/json")
		w.Write([]byte(`{"status": "ok"}`))
	})

	mux.HandleFunc("GET /api/sobre", func(w http.ResponseWriter, r *http.Request){
		sobre := Sobre{
			Nome: "Daniel Ribeiro",
			Cargo: "Estágio Backend",
			Tecnologias: []string{"GO", "HTTP", "GIT", "LINUX"},
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(sobre); err != nil {
			log.Println("Erro ao escrever no json", err)
		}
	})

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request){
		http.ServeFile(w,r, "public/index.html")
	})

	log.Println("Servidor rodando em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}