package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type pageCounts struct {
	Before int64
	After  int64
}

func runVacuum(dbPath string, pages int) (pageCounts, error) {
	before, err := queryPageCount(dbPath)
	if err != nil {
		return pageCounts{}, err
	}
	if err := execSQLite(dbPath, fmt.Sprintf("PRAGMA incremental_vacuum(%d);", pages)); err != nil {
		return pageCounts{}, err
	}
	after, err := queryPageCount(dbPath)
	if err != nil {
		return pageCounts{}, err
	}
	return pageCounts{Before: before, After: after}, nil
}

func queryPageCount(dbPath string) (int64, error) {
	out, err := execSQLiteOutput(dbPath, "PRAGMA page_count;")
	if err != nil {
		return 0, err
	}
	return parsePageCount(string(out))
}

func parsePageCount(out string) (int64, error) {
	for _, field := range strings.Fields(out) {
		n, err := strconv.ParseInt(field, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("parse page count %q: %w", field, err)
		}
		if n < 0 {
			return 0, fmt.Errorf("negative page count %d", n)
		}
		return n, nil
	}
	return 0, fmt.Errorf("empty page count output")
}

func execSQLite(dbPath, sql string) error {
	_, err := execSQLiteOutput(dbPath, sql)
	return err
}

func execSQLiteOutput(dbPath, sql string) ([]byte, error) {
	cmd := exec.Command("sqlite3", dbPath, sql)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			return nil, fmt.Errorf("sqlite3: %w", err)
		}
		return nil, fmt.Errorf("sqlite3: %w: %s", err, msg)
	}
	return out, nil
}
