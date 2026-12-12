// Copyright 2026 Adam Chalkley
//
// https://github.com/atc0005/rdapbootstrap-testing
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.
//
// Code in this file inspired by or generated with the help of Microsoft
// Copilot.

// Package rdapbootstrap_test provides test coverage for exported package
// functionality.
//
//nolint:goconst // ignore "3 occurrences, make it a constant"
package rdapbootstrap_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/atc0005/rdapbootstrap-testing"
)

// TestRDAPServiceUnmarshalJSONCorrectlyHandlesInvalidMockInput covers:
//
// Empty TLD and URL arrays
// Invalid JSON
// Incorrect numbers of array elements
// Incorrect JSON types
// null service entries
// null arrays
// null elements within arrays
func TestRDAPServiceUnmarshalJSONCorrectlyHandlesInvalidMockInput(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    rdapbootstrap.RDAPService
		wantErr bool
	}{
		{
			name:    "empty service",
			input:   `[]`,
			wantErr: true,
		},
		{
			name:    "null service",
			input:   `null`,
			wantErr: true,
		},
		{
			name:    "both arrays null",
			input:   `[null,null]`,
			wantErr: true,
		},
		{
			name:    "TLD array null",
			input:   `[null,["https://rdap.example.com/"]]`,
			wantErr: true,
		},
		{
			name:    "URL array null",
			input:   `[["com"],null]`,
			wantErr: true,
		},
		{
			name:    "both arrays empty",
			input:   `[[],[]]`,
			wantErr: true,
		},
		{
			name:    "TLD array empty",
			input:   `[[],["https://rdap.example.com/"]]`,
			wantErr: true,
		},
		{
			name:    "URL array empty",
			input:   `[["com"],[]]`,
			wantErr: true,
		},
		{
			name:    "null TLD element",
			input:   `[[null],["https://rdap.example.com/"]]`,
			wantErr: true,
		},
		{
			name:    "null URL element",
			input:   `[["com"],[null]]`,
			wantErr: true,
		},
		{
			name:    "null among valid TLDs",
			input:   `[["com",null,"net"],["https://rdap.example.com/"]]`,
			wantErr: true,
		},
		{
			name:    "null among valid URLs",
			input:   `[["com"],["https://rdap.example.com/",null]]`,
			wantErr: true,
		},
		{
			name:    "empty TLD string",
			input:   `[[""],["https://rdap.example.com/"]]`,
			wantErr: true,
		},
		{
			name:    "empty URL string",
			input:   `[["com"],[""]]`,
			wantErr: true,
		},
		{
			name:    "invalid JSON",
			input:   `[["com"],`,
			wantErr: true,
		},
		{
			name:    "missing URL array",
			input:   `[["com"]]`,
			wantErr: true,
		},
		{
			name:    "extra array",
			input:   `[["com"],["https://rdap.example.com/"],[]]`,
			wantErr: true,
		},
		{
			name:    "not an array",
			input:   `{"tlds":["com"],"urls":["https://rdap.example.com/"]}`,
			wantErr: true,
		},
		{
			name:    "invalid TLD type",
			input:   `[[123],["https://rdap.example.com/"]]`,
			wantErr: true,
		},
		{
			name:    "invalid URL type",
			input:   `[["com"],[123]]`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got rdapbootstrap.RDAPService

			err := json.Unmarshal([]byte(tt.input), &got)

			if (err != nil) != tt.wantErr {
				t.Fatalf(
					"json.Unmarshal() error = %v, wantErr %v",
					err,
					tt.wantErr,
				)
			}

			if tt.wantErr {
				return
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"json.Unmarshal() = %+v, want %+v",
					got,
					tt.want,
				)
			}
		})
	}
}

// TestRDAPServiceUnmarshalJSONCorrectlyHandlesValidMockInput covers:
//
// Valid service entries with single and multiple TLDs.
// Multiple RDAP URLs.
func TestRDAPServiceUnmarshalJSONCorrectlyHandlesValidMockInput(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    rdapbootstrap.RDAPService
		wantErr bool
	}{
		{
			name:  "single TLD and URL",
			input: `[["com"],["https://rdap.example.com/"]]`,
			want: rdapbootstrap.RDAPService{
				TLDs: []string{"com"},
				URLs: []string{"https://rdap.example.com/"},
			},
		},
		{
			name:  "multiple TLDs",
			input: `[["com","net"],["https://rdap.example.com/"]]`,
			want: rdapbootstrap.RDAPService{
				TLDs: []string{"com", "net"},
				URLs: []string{"https://rdap.example.com/"},
			},
		},
		{
			name:  "multiple URLs",
			input: `[["org"],["https://rdap1.example.com/","https://rdap2.example.com/"]]`,
			want: rdapbootstrap.RDAPService{
				TLDs: []string{"org"},
				URLs: []string{
					"https://rdap1.example.com/",
					"https://rdap2.example.com/",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got rdapbootstrap.RDAPService

			err := json.Unmarshal([]byte(tt.input), &got)

			if (err != nil) != tt.wantErr {
				t.Fatalf(
					"json.Unmarshal() error = %v, wantErr %v",
					err,
					tt.wantErr,
				)
			}

			if tt.wantErr {
				return
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"json.Unmarshal() = %+v, want %+v",
					got,
					tt.want,
				)
			}
		})
	}
}

// TestRDAPBootstrapUnmarshalJSONCorrectlyHandlesValidCompleteMockInput covers:
//
// Verifying that Go automatically invokes the custom unmarshaler when
// decoding a complete mock bootstrap document.
func TestRDAPBootstrapUnmarshalJSONCorrectlyHandlesValidCompleteMockInput(t *testing.T) {
	input := `{
		"version": "1.0",
		"publication": "2026-12-10T00:00:00Z",
		"description": "RDAP bootstrap file",
		"services": [
			[
				["com", "net"],
				["https://rdap.example.com/"]
			],
			[
				["org"],
				[
					"https://rdap1.example.org/",
					"https://rdap2.example.org/"
				]
			]
		]
	}`

	var got rdapbootstrap.RDAPBootstrap

	if err := json.Unmarshal([]byte(input), &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	want := rdapbootstrap.RDAPBootstrap{
		Version:     "1.0",
		Publication: "2026-12-10T00:00:00Z",
		Description: "RDAP bootstrap file",
		Services: []rdapbootstrap.RDAPService{
			{
				TLDs: []string{"com", "net"},
				URLs: []string{"https://rdap.example.com/"},
			},
			{
				TLDs: []string{"org"},
				URLs: []string{
					"https://rdap1.example.org/",
					"https://rdap2.example.org/",
				},
			},
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf(
			"json.Unmarshal() = %+v, want %+v",
			got,
			want,
		)
	}
}

// TestRDAPBootstrapUnmarshalJSONCorrectlyHandlesInvalidServicesInCompleteMockInput covers:
//
// Verifying that Go automatically invokes the custom unmarshaler when
// decoding a complete mock bootstrap document with invalid services. This
// test asserts that decoding the entire bootstrap document will fail.
func TestRDAPBootstrapUnmarshalJSONCorrectlyHandlesInvalidServicesInCompleteMockInput(t *testing.T) {
	tests := []struct {
		name     string
		services string
	}{
		{
			name:     "null service",
			services: `[null]`,
		},
		{
			name: "null service between valid services",
			services: `[
				[["com"],["https://rdap.example.com/"]],
				null,
				[["net"],["https://rdap.example.net/"]]
			]`,
		},
		{
			name:     "null TLD array",
			services: `[[null,["https://rdap.example.com/"]]]`,
		},
		{
			name:     "null URL array",
			services: `[[["com"],null]]`,
		},
		{
			name:     "null TLD element",
			services: `[[["com",null],["https://rdap.example.com/"]]]`,
		},
		{
			name:     "null URL element",
			services: `[[["com"],["https://rdap.example.com/",null]]]`,
		},
		{
			name:     "empty TLD array",
			services: `[[[],["https://rdap.example.com/"]]]`,
		},
		{
			name:     "empty URL array",
			services: `[[["com"],[]]]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := `{
				"version": "1.0",
				"publication": "2026-12-10T00:00:00Z",
				"description": "RDAP bootstrap file",
				"services": ` + tt.services + `
			}`

			var bootstrap rdapbootstrap.RDAPBootstrap

			err := json.Unmarshal([]byte(input), &bootstrap)
			if err == nil {
				t.Fatal(
					"json.Unmarshal() succeeded; expected error",
				)
			}
		})
	}
}
