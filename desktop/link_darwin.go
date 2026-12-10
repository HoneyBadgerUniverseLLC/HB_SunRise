// SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
// SPDX-License-Identifier: GPL-3.0-or-later
//go:build darwin && cgo

package main

/*
#cgo LDFLAGS: -framework UniformTypeIdentifiers
*/
import "C"
