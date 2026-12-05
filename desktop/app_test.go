// SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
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
