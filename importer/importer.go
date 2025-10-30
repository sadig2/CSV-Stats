// Package importer reads from a CSV file and returns a sorted (data
// structure of your choice) of email domains along with the number of customers
// with e-mail addresses for each domain. This should be able to be ran from the
// CLI and output the sorted domains to the terminal or to a file. Any errors
// should be logged (or handled). Performance matters (this is only ~3k lines,
// but could be 1m lines or run on a small machine).
package importer

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

type DomainData struct {
	Domain string
	// TODO rename to CustomerCount
	CustomerQuantity uint64
}

type CustomerImporter struct {
	path string
}

// NewCustomerImporter returns a new CustomerImporter that reads from file at specified path.
func NewCustomerImporter(path string) *CustomerImporter {
	println("Initialize customer importer")
	return &CustomerImporter{
		path: path,
	}
}

// ImportDomainData reads and returns sorted customer domain data from CSV file.
func (ci CustomerImporter) ImportDomainData() ([]DomainData, error) {
	file, err := os.Open(ci.path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	csvReader := csv.NewReader(file)

	header, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	emailColIndex := slices.Index(header, "email")
	if emailColIndex == -1 {
		return nil, fmt.Errorf("email column not found in CSV")
	}

	lineNum := 1
	domainCounts := make(map[string]uint64)

	for {
		row, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read line #%d: %w", lineNum, err)
		}
		lineNum++

		if emailColIndex >= len(row) {
			return nil, fmt.Errorf("row is too short on line: #%d", lineNum)
		}

		email := row[emailColIndex]

		parts := strings.Split(email, "@")
		if len(parts) != 2 {
			continue
			return nil, fmt.Errorf("invalid email on line #%d: %s", lineNum, email)
		}
		domain := strings.ToLower(parts[1]) // normalize domain to lowercase
		domainCounts[domain]++
	}

	domains := make([]DomainData, 0, len(domainCounts))
	for domain, count := range domainCounts {
		domains = append(domains, DomainData{
			Domain:           domain,
			CustomerQuantity: count,
		})
	}

	slices.SortFunc(domains, func(a, b DomainData) int {
		return strings.Compare(a.Domain, b.Domain)
	})

	return domains, nil
}
