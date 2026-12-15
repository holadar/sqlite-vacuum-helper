package main

import (
	"flag"
	"fmt"
	"os"
)

type options struct {
	DBPath    string
	Pages     int
	Label     string
	ReportURL string
}

func parseOptions(args []string) (options, error) {
	fs := flag.NewFlagSet("vac", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	pages := fs.Int("pages", 200, "maximum pages to vacuum")
	label := fs.String("label", "default", "audit label for reports")
	reportURL := fs.String("report-url", "", "optional JSON report endpoint")
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	if fs.NArg() != 1 {
		return options{}, fmt.Errorf("usage: vac app.db --pages 200")
	}
	if *pages <= 0 {
		return options{}, fmt.Errorf("--pages must be positive")
	}
	return options{
		DBPath:    fs.Arg(0),
		Pages:     *pages,
		Label:     *label,
		ReportURL: *reportURL,
	}, nil
}

func main() {
	opts, err := parseOptions(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	counts, err := runVacuum(opts.DBPath, opts.Pages)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("database:", opts.DBPath)
	fmt.Println("pages requested:", opts.Pages)
	fmt.Println("page_count before:", counts.Before)
	fmt.Println("page_count after:", counts.After)
	fmt.Println("pages freed:", counts.Before-counts.After)

	if opts.ReportURL == "" {
		return
	}
	payload := reportPayload{
		Database: opts.DBPath,
		Pages:    opts.Pages,
		Before:   counts.Before,
		After:    counts.After,
		Freed:    counts.Before - counts.After,
		Label:    opts.Label,
	}
	if err := postReport(opts.ReportURL, payload); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
