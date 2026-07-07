package checker

import (
	"log"
	"net"
	"strings"
)

func CheckDomain(domain string) CheckResult {
	result := CheckResult{Domain: domain}

	// Check MX records
	mxRecords, err := net.LookupMX(domain)
	if err != nil {
		log.Printf("MX lookup error for %s: %v", domain, err)
	} else if len(mxRecords) > 0 {
		result.HasMX = true
	}

	// Check SPF records
	txtRecords, err := net.LookupTXT(domain)
	if err != nil {
		log.Printf("TXT lookup error for %s: %v", domain, err)
	}
	for _, record := range txtRecords {
		if strings.HasPrefix(record, "v=spf1") {
			result.HasSPF = true
			result.SPFRecord = record
			break
		}
	}

	// Check DMARC records
	dmarcRecords, err := net.LookupTXT("_dmarc." + domain)
	if err != nil {
		log.Printf("DMARC lookup error for %s: %v", domain, err)
	}
	for _, record := range dmarcRecords {
		if strings.HasPrefix(record, "v=DMARC1") {
			result.HasDMARC = true
			result.DMARCRecord = record
			break
		}
	}

	return result
}