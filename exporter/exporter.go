package exporter

import (
	"encoding/csv"
	"fmt"
	"io"
	"stats/importer"
)

type CustomerExporter struct {
	output io.Writer
}

// NewCustomerExporter returns a new CustomerExporter that writes customer
// domain data to specified file.
func NewCustomerExporter(output io.Writer) *CustomerExporter {
	return &CustomerExporter{
		output: output,
	}
}

// ExportData writes sorted customer domain data to a CSV file. If file already
// exists, it should be truncated.
func (ex CustomerExporter) ExportData(data []importer.DomainData) error {
	if len(data) == 0 {
		return fmt.Errorf("no data to export")
	}

	csvWriter := csv.NewWriter(ex.output)
	defer csvWriter.Flush()
	csvWriter.Write([]string{"domain", "count"})
	for _, d := range data {
		row := []string{d.Domain, fmt.Sprint(d.CustomerQuantity)}
		if err := csvWriter.Write(row); err != nil {
			return fmt.Errorf("failed to write row: %w", err)
		}
	}
	return nil
}
