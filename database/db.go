package database

import (
	"database/sql"
	"time"

	"github.com/ZeusDL/email-security-checker/checker"
	_ "modernc.org/sqlite"
)

func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// Create table if it doesn't exist
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS domain_checks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		domain TEXT NOT NULL,
		hasMX BOOLEAN,
		hasSPF BOOLEAN,
		spfRecord TEXT,
		hasDMARC BOOLEAN,
		dmarcRecord TEXT,
		checkedAt DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_domain ON domain_checks(domain);
	CREATE INDEX IF NOT EXISTS idx_checkedAt ON domain_checks(checkedAt);
	`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		return nil, err
	}

	return db, nil
}

// SaveCheck saves a domain check result to the database
func SaveCheck(db *sql.DB, result checker.CheckResult) error {
	query := `
	INSERT INTO domain_checks (domain, hasMX, hasSPF, spfRecord, hasDMARC, dmarcRecord, checkedAt)
	VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	_, err := db.Exec(query,
		result.Domain,
		result.HasMX,
		result.HasSPF,
		result.SPFRecord,
		result.HasDMARC,
		result.DMARCRecord,
		time.Now(),
	)
	return err
}

// GetAllResults gets all domain checks from the database
func GetAllResults(db *sql.DB, limit int) ([]checker.CheckResult, error) {
	query := `
	SELECT domain, hasMX, hasSPF, spfRecord, hasDMARC, dmarcRecord
	FROM domain_checks
	ORDER BY checkedAt DESC
	LIMIT ?
	`

	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]checker.CheckResult, 0)
	for rows.Next() {
		var r checker.CheckResult
		err := rows.Scan(&r.Domain, &r.HasMX, &r.HasSPF, &r.SPFRecord, &r.HasDMARC, &r.DMARCRecord)
		if err != nil {
			return nil, err
		}
		results = append(results, r)
	}

	return results, nil
}

// GetDomainHistory gets all checks for a specific domain
func GetDomainHistory(db *sql.DB, domain string) ([]checker.CheckResult, error) {
	query := `
	SELECT domain, hasMX, hasSPF, spfRecord, hasDMARC, dmarcRecord
	FROM domain_checks
	WHERE domain = ?
	ORDER BY checkedAt DESC
	LIMIT 10
	`

	rows, err := db.Query(query, domain)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]checker.CheckResult, 0)
	for rows.Next() {
		var r checker.CheckResult
		err := rows.Scan(&r.Domain, &r.HasMX, &r.HasSPF, &r.SPFRecord, &r.HasDMARC, &r.DMARCRecord)
		if err != nil {
			return nil, err
		}
		results = append(results, r)
	}

	return results, nil
}
