package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseOptionsDefaults(t *testing.T) {
	opts, err := parseOptions([]string{"app.db"})
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	if opts.Pages != 200 {
		t.Fatalf("pages = %d, want 200", opts.Pages)
	}
	if opts.Label != "default" {
		t.Fatalf("label = %q, want default", opts.Label)
	}
	if opts.DBPath != "app.db" {
		t.Fatalf("db path = %q, want app.db", opts.DBPath)
	}
}

func TestParseOptionsRejectsMissingDatabase(t *testing.T) {
	if _, err := parseOptions(nil); err == nil {
		t.Fatal("expected missing database error")
	}
}

func TestParseOptionsRejectsZeroPages(t *testing.T) {
	if _, err := parseOptions([]string{"app.db", "--pages", "0"}); err == nil {
		t.Fatal("expected zero pages error")
	}
}

func TestParsePageCount(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{name: "plain", input: "42", want: 42},
		{name: "spaces", input: " 7 ", want: 7},
		{name: "zero", input: "0", want: 0},
		{name: "negative", input: "-3", wantErr: true},
		{name: "empty", input: "", wantErr: true},
		{name: "text", input: "not-a-number", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePageCount(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parsePageCount: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestPostReport(t *testing.T) {
	var got reportPayload
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("content type = %q", r.Header.Get("Content-Type"))
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	payload := reportPayload{
		Database: "app.db",
		Pages:    200,
		Before:   10,
		After:    8,
		Freed:    2,
		Label:    "web-01",
	}
	if err := postReport(server.URL, payload); err != nil {
		t.Fatalf("postReport: %v", err)
	}
	if got.Label != "web-01" {
		t.Fatalf("label = %q, want web-01", got.Label)
	}
}

func TestPostReportRejectsServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()
	payload := reportPayload{Database: "app.db"}
	if err := postReport(server.URL, payload); err == nil {
		t.Fatal("expected server error")
	}
}
