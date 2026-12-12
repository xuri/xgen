// Copyright 2020 - 2026 The xgen Authors. All rights reserved. Use of this
// source code is governed by a BSD-style license that can be found in the
// LICENSE file.
//
// Package xgen written in pure Go providing a set of functions that allow you
// to parse XSD (XML schema files). This library needs Go version 1.26.0 or
// later.

package xgen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenTypeScriptEnumMemberName(t *testing.T) {
	for in, want := range map[string]string{
		"Foo":     "Foo",
		"FOO.BAR": "FOO_BAR",
		"a-b c":   "a_b_c",
		"1st":     "_1st",
		"snake_1": "snake_1",
		"":        "_",
	} {
		assert.Equal(t, want, genTypeScriptEnumMemberName(in), in)
	}
}

func TestParseTypeScriptEnumIllegalCharacters(t *testing.T) {
	dir := t.TempDir()
	xsd := filepath.Join(dir, "enum.xsd")
	require.NoError(t, os.WriteFile(xsd, []byte(`<?xml version="1.0" encoding="UTF-8"?>
<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
  <xs:simpleType name="SecurityType">
    <xs:restriction base="xs:string">
      <xs:enumeration value="FOO.BAR"/>
      <xs:enumeration value="baz"/>
    </xs:restriction>
  </xs:simpleType>
</xs:schema>
`), 0o600))
	parser := NewParser(&Options{
		FilePath:            xsd,
		InputDir:            dir,
		OutputDir:           dir,
		Lang:                "TypeScript",
		IncludeMap:          make(map[string]bool),
		LocalNameNSMap:      make(map[string]string),
		NSSchemaLocationMap: make(map[string]string),
		ParseFileList:       make(map[string]bool),
		ParseFileMap:        make(map[string][]interface{}),
		ProtoTree:           make([]interface{}, 0),
	})
	require.NoError(t, parser.Parse())
	out, err := os.ReadFile(xsd + ".ts")
	require.NoError(t, err)
	assert.Contains(t, string(out), "FOO_BAR = 'FOO.BAR',")
	assert.Contains(t, string(out), "baz = 'baz',")
}
