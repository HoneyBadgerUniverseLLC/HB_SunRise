// SPDX-License-Identifier: GPL-3.0-or-later
//go:build darwin && cgo

package main

/*
#cgo LDFLAGS: -framework UniformTypeIdentifiers
*/
import "C"
