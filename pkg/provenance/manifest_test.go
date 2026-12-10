// SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
// SPDX-License-Identifier: GPL-3.0-or-later
package provenance

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/James-HoneyBadger/hb-sunrise/pkg/converters/msmoney"
	"os"
	"path/filepath"
	"testing"
)

func TestManifest(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ledger.csv")
	if e := os.WriteFile(p, []byte("test"), 0600); e != nil {
		t.Fatal(e)
	}
	d := &msmoney.ExtractedData{Transactions: []msmoney.ExtractedTransaction{{SourceHandle: 42, SourceAmount: -12345, Type: msmoney.ExtractedTypeExpense}}}
	if e := Write(p, "source", "dev", d); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(p + ".manifest.json")
	if e != nil {
		t.Fatal(e)
	}
	var doc struct {
		ExportSHA256     string
		ExtractedRecords []record
	}
	if e = json.Unmarshal(b, &doc); e != nil {
		t.Fatal(e)
	}
	if doc.ExportSHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte("test"))) || len(doc.ExtractedRecords) != 1 || doc.ExtractedRecords[0].Original != "-12345" {
		t.Fatalf("%+v", doc)
	}
	if e = Write(p, "source", "dev", d); e == nil {
		t.Fatal("overwrote existing manifest")
	}
}
