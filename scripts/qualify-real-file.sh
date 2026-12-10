#!/bin/sh
# SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
# SPDX-License-Identifier: GPL-3.0-or-later
# Run locally only; do not put the sample in the repository.
set -eu
cd "$(dirname "$0")/.."
: "${MSISAM_SAMPLE_FILE:?Set MSISAM_SAMPLE_FILE to an explicitly selected local Money archive}"
case "$MSISAM_SAMPLE_FILE" in /*) ;; *) echo 'Use an absolute archive path' >&2; exit 2;; esac
test -f "$MSISAM_SAMPLE_FILE"
go test -count=1 -run 'TestRealDatabaseExtract|TestOpenRealDatabase|TestRealDatabaseTables' ./pkg/converters/msmoney ./pkg/converters/msmoney/msisam
echo 'Compare decoded counts and totals with independent reference records before approving the release.'
