package handlers

import (
	"database/sql"
	"html/template"
	"net/http"

	"github.com/ZeusDL/email-security-checker/database"
)

// HomeHandler serves the home page
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

// ResultsHandler serves the results page
func ResultsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		results, err := database.GetAllResults(db, 100)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		tmpl, err := template.ParseFiles("templates/results.html")
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, results)
	}
}