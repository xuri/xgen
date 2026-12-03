// Copyright 2026 - 2026 The xgen Authors. All rights reserved. Use of this
// source code is governed by a BSD-style license that can be found in the
// LICENSE file.
//
// Package xgen written in pure Go providing a set of functions that allow you
// to parse XSD (XML schema files). This library needs Go version 1.25.0 or
// later.

package xgen

import (
	"strings"
	"testing"
)

func TestToTitleUnicodeExpansion(t *testing.T) {
	for input, want := range map[string]string{"": "", "schemaField": "SchemaField", "éclair": "Éclair", "ȿuffix": "Ȿuffix", "東京": "東京"} {
		if got := ToTitle(input); got != want {
			t.Errorf("ToTitle(%q) = %q, want %q", input, got, want)
		}
	}
}

func BenchmarkToTitleLongName(b *testing.B) {
	name := "field" + strings.Repeat("Name", 64)
	b.ReportAllocs()
	for b.Loop() {
		_ = ToTitle(name)
	}
}
