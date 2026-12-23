// SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
// SPDX-License-Identifier: GPL-3.0-or-later
package provenance

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/James-HoneyBadger/hb-sunrise/pkg/converters/msmoney"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"time"
)

type record struct {
	Index          int    `json:"extractedRecordOrder"`
	Handle         string `json:"sourceTransactionHandle"`
	Original       string `json:"sourceSignedTenThousandths"`
	TransferStatus string `json:"transferStatus,omitempty"`
}

// Write creates a private, non-overwriting sidecar. Validation counts are grouped by finding kind; diagnostics and export names may contain sensitive data.
func Write(path, sourceHash, version string, data *msmoney.ExtractedData) error {
	return WriteScoped(path, sourceHash, version, data, false)
}

func WriteScoped(path, sourceHash, version string, data *msmoney.ExtractedData, filtered bool) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	findings := map[string]int{}
	if !filtered {
		for _, v := range msmoney.ValidateTransactions(data).Findings {
			findings[string(v.Kind)]++
		}
	}
	records := make([]record, 0, len(data.Transactions))
	transferTotal := 0
	transferMatched := 0
	for i, t := range data.Transactions {
		r := record{Index: i + 1, Handle: strconv.FormatInt(t.SourceHandle, 10), Original: strconv.FormatInt(t.SourceAmount, 10)}
		if t.Type == msmoney.ExtractedTypeTransfer {
			transferTotal++
			r.TransferStatus = "unresolved"
			if t.TransferAmount != 0 {
				transferMatched++
				r.TransferStatus = "heuristically matched"
			}
		}
		records = append(records, r)
	}
	revision := "unknown"
	if b, ok := debug.ReadBuildInfo(); ok {
		for _, s := range b.Settings {
			if s.Key == "vcs.revision" {
				revision = s.Value
			}
		}
	}
	diagnostics := data.Diagnostics
	diagnostics.Samples = nil
	doc := struct {
		Schema          int                      `json:"schema"`
		Filtered        bool                     `json:"filteredExport"`
		SourceSHA256    string                   `json:"sourceSha256"`
		ExportSHA256    string                   `json:"exportSha256"`
		ExportFile      string                   `json:"exportFile"`
		Version         string                   `json:"version"`
		Revision        string                   `json:"revision"`
		Created         string                   `json:"createdUtc"`
		Accounts        int                      `json:"accounts"`
		Skipped         msmoney.SkippedBreakdown `json:"skipped"`
		SkippedReasons  []string                 `json:"skippedReasons,omitempty"`
		TransferMatches struct {
			Total      int `json:"total"`
			Matched    int `json:"matched"`
			Unresolved int `json:"unresolved"`
		} `json:"transferMatches"`
		Findings    map[string]int               `json:"findingCounts"`
		Diagnostics msmoney.ExtractedDiagnostics `json:"diagnostics"`
		Records     []record                     `json:"extractedRecords"`
	}{
		Schema:         1,
		Filtered:       filtered,
		SourceSHA256:   sourceHash,
		ExportSHA256:   hex.EncodeToString(h.Sum(nil)),
		ExportFile:     filepath.Base(path),
		Version:        version,
		Revision:       revision,
		Created:        time.Now().UTC().Format(time.RFC3339),
		Accounts:       len(data.Accounts),
		Skipped:        data.Skipped,
		SkippedReasons: data.Skipped.Reasons(),
		Findings:       findings,
		Diagnostics:    diagnostics,
		Records:        records,
	}
	doc.TransferMatches.Total = transferTotal
	doc.TransferMatches.Matched = transferMatched
	doc.TransferMatches.Unresolved = transferTotal - transferMatched
	out := path + ".manifest.json"
	w, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	err = enc.Encode(doc)
	ce := w.Close()
	if err != nil {
		os.Remove(out)
		return err
	}
	if ce != nil {
		os.Remove(out)
		return ce
	}
	return nil
}
