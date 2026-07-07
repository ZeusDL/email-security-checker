package main

import (
	"log"
	"net/http"

	"github.com/ZeusDL/email-security-checker/database"
	"github.com/ZeusDL/email-security-checker/handlers"
	"github.com/gorilla/mux"
)

func main() {
	db, err := database.InitDB("domain_checks.db")
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer db.Close()

	r := mux.NewRouter()
	r.HandleFunc("/", handlers.HomeHandler).Methods(http.MethodGet)
	r.HandleFunc("/results", handlers.ResultsHandler(db)).Methods(http.MethodGet)
	r.HandleFunc("/api/check", handlers.CheckDomainAPI(db)).Methods(http.MethodPost)
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	addr := ":8080"
	log.Printf("Server starting at %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
