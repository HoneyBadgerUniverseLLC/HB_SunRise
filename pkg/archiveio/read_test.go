// SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
// SPDX-License-Identifier: GPL-3.0-or-later
package archiveio

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadLimit(t *testing.T) {
	p := filepath.Join(t.TempDir(), "archive.mny")
	if err := os.WriteFile(p, []byte("1234"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HB_SUNRISE_MAX_SOURCE_BYTES", "4")
	if b, e := Read(p); e != nil || string(b) != "1234" {
		t.Fatalf("%q %v", b, e)
	}
	t.Setenv("HB_SUNRISE_MAX_SOURCE_BYTES", "3")
	if _, e := Read(p); e == nil {
		t.Fatal("accepted oversized input")
	}
	if _, e := Read(filepath.Dir(p)); e == nil {
		t.Fatal("accepted directory")
	}
}
