package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"stats/exporter"
	"stats/importer"
	"time"
)

type Options struct {
	inFile  string
	outFile string
}

func readOptions() *Options {
	opts := &Options{}

	flag.StringVar(&opts.inFile, "input", "customers.csv", "path to input CSV file")
	flag.StringVar(&opts.outFile, "output", "", "path to output CSV file")
	flag.Parse()

	return opts
}

func main() {
	start := time.Now()
	opts := readOptions()
	if err := run(opts); err != nil {
		log.Printf("error: %v\n", err)
		os.Exit(1)
	}
	end := time.Now()
	fmt.Printf("\n\nfinished in: %d ms\n", end.Sub(start).Milliseconds())
}

func run(opts *Options) error {
	importer := importer.NewCustomerImporter(opts.inFile)
	data, err := importer.ImportDomainData()
	if err != nil {
		return fmt.Errorf("failed to import domain data: %w", err)
	}

	var outputWriter io.Writer
	if opts.outFile != "" {
		// open for writing
		outputFile, err := os.OpenFile(opts.outFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			return fmt.Errorf("failed to open output file: %w", err)
		}

		outputWriter = outputFile
	} else {
		outputWriter = os.Stdout
	}
	exporter := exporter.NewCustomerExporter(outputWriter)
	if err := exporter.ExportData(data); err != nil {
		return fmt.Errorf("failed to export domain data: %w", err)
	}
	return nil
}
