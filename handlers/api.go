package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/ZeusDL/email-security-checker/checker"
	"github.com/ZeusDL/email-security-checker/database"
)

type CheckRequest struct {
	Domain string `json:"domain"`
}

// CheckDomainAPI handles single domain checks via API
func CheckDomainAPI(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var req CheckRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}

		domain := strings.TrimSpace(req.Domain)
		if domain == "" {
			http.Error(w, "Domain is required", http.StatusBadRequest)
			return
		}

		// Check the domain
		result := checker.CheckDomain(domain)

		// Save to database
		err := database.SaveCheck(db, result)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		// Return result as JSON
		json.NewEncoder(w).Encode(result)
	}
}

// HistoryAPI gets all checks for a specific domain
func HistoryAPI(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		domain := r.URL.Query().Get("domain")
		if domain == "" {
			http.Error(w, "Domain parameter required", http.StatusBadRequest)
			return
		}

		results, err := database.GetDomainHistory(db, domain)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(results)
	}
}