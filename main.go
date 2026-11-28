package main

import (
	"log"
	"net/http"
)


func main(){
	mux := http.NewServeMux();

	mux.HandleFunc("GET /api/saude", func(w http.ResponseWriter, r *http.Request){
		w.Header().Set("Content-type", "application/json")
		w.Write([]byte(`{"status": "ok"}`))
	})

	log.Println("Servidor rodando em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}