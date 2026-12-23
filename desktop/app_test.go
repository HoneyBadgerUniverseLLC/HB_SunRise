// SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/James-HoneyBadger/hb-sunrise/pkg/converters/msmoney"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/James-HoneyBadger/hb-sunrise/pkg/converters/msmoney/synthetic"
)

// TestRecentFilesWithoutStoreReturnsEmptyList guards the window against a
// JSON null: it reads the list on first render, and a nil slice would arrive
// as null and crash the component into a blank window.
func TestRecentFilesWithoutStoreReturnsEmptyList(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("AppData", filepath.Join(home, "appdata"))
	t.Setenv("HOME", home)

	recent := NewApp().RecentFiles()

	if recent == nil {
		t.Fatal("RecentFiles returned nil; a nil slice becomes JSON null in the window")
	}

	if len(recent) != 0 {
		t.Fatalf("RecentFiles returned %d entries, want 0", len(recent))
	}
}

// TestInspectRowsConcurrentPageWalks runs raw inspection pages in parallel, as
// the window does when a user pages quickly. The inspection Database memoizes
// its pages on first use, so without serialization this races; the test only
// proves it under the race detector, where it must never report a race.
func TestInspectRowsConcurrentPageWalks(t *testing.T) {
	app := NewApp()
	app.ctx = context.Background()

	path := filepath.Join(t.TempDir(), "synthetic.mny")

	if err := os.WriteFile(path, synthetic.MoneyFile(), 0o600); err != nil {
		t.Fatalf("write synthetic database: %v", err)
	}

	if _, err := app.Inspect(path); err != nil {
		t.Fatalf("inspect synthetic database: %v", err)
	}

	var group sync.WaitGroup

	for range 8 {
		group.Add(1)

		go func() {
			defer group.Done()

			if _, err := app.InspectRows("TRN", 0, 50); err != nil {
				t.Errorf("inspect rows: %v", err)
			}
		}()
	}

	group.Wait()
}

func TestPrivateSessionDoesNotWriteRecent(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("AppData", home)
	a := NewApp()
	a.SetPrivateSession(true)
	a.addRecent("/private/archive.mny")
	if len(a.RecentFiles()) != 0 {
		t.Fatal("private paths visible")
	}
	a.SetPrivateSession(false)
	if len(a.RecentFiles()) != 0 {
		t.Fatal("private path persisted")
	}
}

func TestTransactionWireAndFilteredExport(t *testing.T) {
	data := &msmoney.ExtractedData{Transactions: []msmoney.ExtractedTransaction{
		{Type: msmoney.ExtractedTypeExpense, Amount: 9007199254740993, SourceHandle: 10, SourceAmount: -900719925474099300, Currency: "USD", Memo: "first"},
		{Type: msmoney.ExtractedTypeIncome, Amount: 123, SourceHandle: 11, SourceAmount: 12300, Currency: "USD", Memo: "second"},
	}}
	view := buildExtractionView("test.mny", []byte("source"), data, msmoney.ValidateTransactions(data), time.Now())
	wire, err := json.Marshal(view.Transactions[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(wire), `"amount":"9007199254740993"`) {
		t.Fatal(string(wire))
	}
	a := NewApp()
	a.session = view
	a.extracted = data
	path := filepath.Join(t.TempDir(), "filtered.csv")
	if err = a.ExportFiltered(path, "csv", view.File.Sha256, []int{1}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "first") || !strings.Contains(string(b), "second") {
		t.Fatal("filtered rows incorrect")
	}
	b, err = os.ReadFile(path + ".manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"filteredExport": true`) || !strings.Contains(string(b), `"sourceTransactionHandle": "11"`) {
		t.Fatal("manifest missing selected record")
	}
	if err = a.ExportFiltered(filepath.Join(t.TempDir(), "bad.csv"), "csv", "wrong", []int{1}); err == nil {
		t.Fatal("accepted stale session")
	}
	if err = a.ExportFiltered(filepath.Join(t.TempDir(), "duplicate.csv"), "csv", view.File.Sha256, []int{1, 1}); err == nil {
		t.Fatal("accepted repeated index")
	}
}

func TestFilteredExportFormatsManifestAndRejections(t *testing.T) {
	day := time.Date(2024, 3, 5, 0, 0, 0, 0, time.UTC)
	data := &msmoney.ExtractedData{
		Accounts: []msmoney.ExtractedAccount{{Name: "Checking", Currency: "USD"}},
		Transactions: []msmoney.ExtractedTransaction{
			{Time: day, Type: msmoney.ExtractedTypeExpense, Account: "Checking", Currency: "USD", Amount: 125, Memo: "first", SourceHandle: 10, SourceAmount: -12500, Payee: "Cafe"},
			{Time: day, Type: msmoney.ExtractedTypeIncome, Account: "Checking", Currency: "USD", Amount: 250, Memo: "excluded", SourceHandle: 11, SourceAmount: 25000, Payee: "Employer"},
			{Time: day, Type: msmoney.ExtractedTypeExpense, Account: "Checking", Currency: "USD", Amount: 375, Memo: "third", SourceHandle: 12, SourceAmount: -37500, Payee: "Shop"},
		},
	}
	source := []byte("synthetic source bytes")
	view := buildExtractionView("source.mny", source, data, msmoney.ValidateTransactions(data), time.Now())
	app := NewApp()
	app.session = view
	app.extracted = data

	for _, key := range []string{"csv", "tsv", "json"} {
		path := filepath.Join(t.TempDir(), "filtered."+key)
		if err := app.ExportFiltered(path, key, view.File.Sha256, []int{0, 2}); err != nil {
			t.Fatalf("%s filtered export: %v", key, err)
		}
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := string(body)
		if !strings.Contains(text, "first") || !strings.Contains(text, "third") || strings.Contains(text, "excluded") {
			t.Fatalf("%s filtered rows incorrect: %s", key, text)
		}
		manifestBody, err := os.ReadFile(path + ".manifest.json")
		if err != nil {
			t.Fatal(err)
		}
		var manifest struct {
			Filtered     *bool  `json:"filteredExport"`
			SourceSHA256 string `json:"sourceSha256"`
			ExportSHA256 string `json:"exportSha256"`
			Records      []struct {
				Handle string `json:"sourceTransactionHandle"`
			} `json:"extractedRecords"`
		}
		if err := json.Unmarshal(manifestBody, &manifest); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(body)
		if manifest.Filtered == nil || !*manifest.Filtered || manifest.SourceSHA256 != view.File.Sha256 || manifest.ExportSHA256 != hex.EncodeToString(sum[:]) {
			t.Fatalf("%s manifest scope or hashes incorrect: %+v", key, manifest)
		}
		if len(manifest.Records) != 2 || manifest.Records[0].Handle != "10" || manifest.Records[1].Handle != "12" {
			t.Fatalf("%s manifest records = %+v", key, manifest.Records)
		}
	}

	for _, key := range []string{"honeyledger", "xlsx", "qif"} {
		path := filepath.Join(t.TempDir(), "unsupported."+key)
		err := app.ExportFiltered(path, key, view.File.Sha256, []int{0})
		if err == nil || !strings.Contains(err.Error(), "CSV, TSV and JSON only") {
			t.Fatalf("%s filtered export error = %v", key, err)
		}
		if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
			t.Fatalf("%s filtered export created a file", key)
		}
	}

	if err := app.ExportFiltered(filepath.Join(t.TempDir(), "bad.csv"), "csv", "wrong", []int{0}); err == nil {
		t.Fatal("accepted stale source hash")
	}
	if err := app.ExportFiltered(filepath.Join(t.TempDir(), "duplicate.csv"), "csv", view.File.Sha256, []int{0, 0}); err == nil {
		t.Fatal("accepted repeated index")
	}
	if err := app.ExportFiltered(filepath.Join(t.TempDir(), "empty.csv"), "csv", view.File.Sha256, nil); err == nil {
		t.Fatal("accepted empty selection")
	}
	if err := app.ExportFiltered(filepath.Join(t.TempDir(), "range.csv"), "csv", view.File.Sha256, []int{3}); err == nil {
		t.Fatal("accepted out-of-range index")
	}

	existingPath := filepath.Join(t.TempDir(), "existing.csv")
	if err := os.WriteFile(existingPath, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := app.ExportFiltered(existingPath, "csv", view.File.Sha256, []int{0}); err == nil {
		t.Fatal("overwrote existing export")
	}
	if body, err := os.ReadFile(existingPath); err != nil || string(body) != "keep" {
		t.Fatalf("existing export changed: %q %v", body, err)
	}
}
