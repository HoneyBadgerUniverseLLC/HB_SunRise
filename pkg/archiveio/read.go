// SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
// SPDX-License-Identifier: GPL-3.0-or-later
package archiveio

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

// DefaultLimit bounds memory used by the source archive (not decompressed data).
const DefaultLimit int64 = 512 << 20

func Read(path string) ([]byte, error) {
	limit := DefaultLimit
	if v := os.Getenv("HB_SUNRISE_MAX_SOURCE_BYTES"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n <= 0 || n > DefaultLimit {
			return nil, fmt.Errorf("HB_SUNRISE_MAX_SOURCE_BYTES must be between 1 and %d", DefaultLimit)
		}
		limit = n
	}
	pre, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !pre.Mode().IsRegular() {
		return nil, fmt.Errorf("source must be a regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("source must be a regular file")
	}
	if info.Size() > limit {
		return nil, fmt.Errorf("source exceeds %d-byte limit", limit)
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("source exceeds %d-byte limit", limit)
	}
	return data, nil
}
