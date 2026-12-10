// SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/James-HoneyBadger/hb-sunrise/pkg/converters/msmoney/synthetic"
	"github.com/abemedia/go-cabinet"
)

func TestInspectBackupPreservesOriginalProvenance(t *testing.T) {
	app := NewApp()
	app.ctx = context.Background()
	path := filepath.Join(t.TempDir(), "fixture.mbf")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	writer := cabinet.NewWriter(file)
	member, err := writer.Create("money.db")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = member.Write(synthetic.MoneyFile()); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err = file.Close(); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	view, err := app.Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	if view.File.Sha256 != fmt.Sprintf("%x", sha256.Sum256(original)) || view.File.Size != int64(len(original)) {
		t.Fatal("backup provenance changed")
	}
	rows, err := app.InspectRows("TRN", 0, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows.Rows) == 0 {
		t.Fatal("no transaction rows")
	}
}
