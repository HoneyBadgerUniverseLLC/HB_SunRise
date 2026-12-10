// SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
// SPDX-License-Identifier: GPL-3.0-or-later

package msisam

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTruncatedMoneyFieldCannotReadTrailer(t *testing.T) {
	for _, withVariable := range []bool{false, true} {
		columns := []testColumn{{name: "amount", kind: ColumnTypeMoney, fixed: true, size: 8}}
		var values [][]byte
		if withVariable {
			columns = append(columns, testColumn{name: "label", kind: ColumnTypeText, size: 20})
			values = [][]byte{[]byte("label")}
		}
		pages := definitionPages(2, 2, columns)
		bad := packRow(len(columns), []byte{3}, []byte{1, 2, 3, 4, 5, 6}, values)
		good := packRow(len(columns), []byte{3}, []byte{1, 2, 3, 4, 5, 6, 7, 8}, values)
		pages = append(pages, buildDataPage(1, [][]byte{bad, good}))
		db, err := Open(buildDatabaseFromPages(pages...))
		require.NoError(t, err)
		def, err := db.Definition(1)
		require.NoError(t, err)
		diag := &Diagnostics{}
		db.SetDiagnostics(diag)
		visited := 0
		require.NoError(t, db.EachRow(context.Background(), def, func(f []Field) error {
			visited++
			assert.Equal(t, []byte{1, 2, 3, 4, 5, 6, 7, 8}, f[0].Data)
			return nil
		}))
		assert.Equal(t, 1, visited)
		assert.Equal(t, 1, diag.CorruptRows)
	}
}

func TestInvalidPageRowCountsAreErrors(t *testing.T) {
	for _, owner := range []int{1, catalogPage} {
		pages := definitionPages(1, 2, []testColumn{{name: "amount", kind: ColumnTypeMoney, fixed: true, size: 8}})
		page := buildDataPage(owner, nil)
		putU16(page, rowCountOffset, PageSize/2)
		pages = append(pages, page)
		db, err := Open(buildDatabaseFromPages(pages...))
		require.NoError(t, err)
		if owner == catalogPage {
			_, err = db.Catalog()
		} else {
			def, e := db.Definition(1)
			require.NoError(t, e)
			err = db.EachRow(context.Background(), def, func([]Field) error { t.Fatal("visited corrupt page"); return nil })
		}
		require.ErrorIs(t, err, ErrCorruptRow)
	}
}

func TestCatalogDeletedSlotsAndDiagnosticDeduplication(t *testing.T) {
	pages := definitionPages(1, 2, []testColumn{{name: "hthing", kind: ColumnTypeLongInt, fixed: true, size: 4}})
	good := packRow(2, []byte{3}, []byte{1, 0, 0, 0}, [][]byte{[]byte("THING")})
	bad := packRow(2, []byte{3}, []byte{255, 255, 255, 255}, [][]byte{[]byte("BAD")})
	page := buildDataPage(catalogPage, [][]byte{good, bad, bad})
	offset, _ := readU16(page, rowStartTable+2)
	putU16(page, rowStartTable+2, offset|rowDeletedFlag)
	pages = append(pages, page)
	db, err := Open(buildDatabaseFromPages(pages...))
	require.NoError(t, err)
	diag := &Diagnostics{}
	db.SetDiagnostics(diag)
	for range 6 {
		entries, err := db.Catalog()
		require.NoError(t, err)
		require.Len(t, entries, 1)
		assert.Equal(t, "THING", entries[0].Name)
	}
	assert.Equal(t, 1, diag.UnknownCatalogEntries)
	require.Len(t, diag.CatalogEntrySample, 1)
	assert.Equal(t, 2, diag.CatalogEntrySample[0].Slot)
}
