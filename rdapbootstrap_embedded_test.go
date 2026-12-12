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
package rdapbootstrap_test

import (
	_ "embed"
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/atc0005/rdapbootstrap-testing"
)

/*****************************************************************************
	These tests reference the embedded local snapshots of the IANA RDAP DNS
	bootstrap registry files.
*****************************************************************************/

// PreviousEmbeddedBootstrapRegistryFile is an embedded copy of the prior
// version of the RDAP Bootstrap Service Registry for Domain Name Space file.
// It's unlikely that this will be needed in practice as an exported value so
// we keep it strictly in the tests for now.
//
//go:embed dns-previous.json
var PreviousEmbeddedBootstrapRegistryFile []byte //nolint:gochecknoglobals // embed requires this to be package level

// Friendly alias for the current embedded version of the the RDAP Bootstrap
// Service Registry for Domain Name Space file. It's unlikely that this alias
// will be needed in practice as an exported value so we keep it strictly in
// the tests for now.
var CurrentEmbeddedBootstrapRegistryFile = rdapbootstrap.EmbeddedRegistryFile

// TestPreviousEmbeddedBootstrapFileSuccessfullyUnmarshals verifies that the
// complete IANA DNS bootstrap registry can be decoded successfully.
//
// This also exercises RDAPService.UnmarshalJSON for every service entry
// contained in the registry.
func TestPreviousEmbeddedBootstrapFileSuccessfullyUnmarshals(t *testing.T) {
	helperRDAPBootstrapUnmarshal(t, PreviousEmbeddedBootstrapRegistryFile)
}

func TestCurrentEmbeddedBootstrapFileSuccessfullyUnmarshals(t *testing.T) {
	helperRDAPBootstrapUnmarshal(t, CurrentEmbeddedBootstrapRegistryFile)
}

// TestCurrentEmbeddedBootstrapFileContainsTLDAndURLEntriesInRDAPServiceField
// validates the decoded service entries against the expected structure of an
// IANA RDAP DNS Bootstrap file.
func TestPreviousEmbeddedBootstrapFileContainsTLDAndURLEntriesInRDAPServiceField(t *testing.T) {
	helperRDAPBootstrapServicesContainsTLDAndURLEntries(t, PreviousEmbeddedBootstrapRegistryFile)
}

// TestCurrentEmbeddedBootstrapFileContainsTLDAndURLEntriesInRDAPServiceField
// validates the decoded service entries against the expected structure of an
// IANA RDAP DNS Bootstrap file.
func TestCurrentEmbeddedBootstrapFileContainsTLDAndURLEntriesInRDAPServiceField(t *testing.T) {
	helperRDAPBootstrapServicesContainsTLDAndURLEntries(t, CurrentEmbeddedBootstrapRegistryFile)
}

// helperRDAPBootstrapUnmarshal is a helper test function which verifies that
// a given embedded copy of the complete IANA DNS bootstrap registry can be
// decoded successfully.
//
// This also exercises RDAPService.UnmarshalJSON for every service entry
// contained in the registry.
func helperRDAPBootstrapUnmarshal(t *testing.T, embeddedInput []byte) {
	t.Helper()

	var bootstrap rdapbootstrap.RDAPBootstrap

	if err := json.Unmarshal(embeddedInput, &bootstrap); err != nil {
		t.Fatalf("failed to unmarshal DNS bootstrap: %v", err)
	}

	if bootstrap.Version == "" {
		t.Error("bootstrap version is empty")
	}

	if bootstrap.Publication == "" {
		t.Error("bootstrap publication is empty")
	}

	if len(bootstrap.Services) == 0 {
		t.Fatal("bootstrap contains no services")
	}

	t.Logf("Version: %s", bootstrap.Version)
	t.Logf("Publication: %s", bootstrap.Publication)
	t.Logf("Services: %d", len(bootstrap.Services))
}

// helperRDAPBootstrapServicesContainsTLDAndURLEntries is a helper test
// function for asserting that a given embedded copy of the dns.json file
// successfully validates the decoded service entries against the expected
// structure of an IANA RDAP DNS Bootstrap file.
//
// Every service must contain at least one TLD and one RDAP URL.
func helperRDAPBootstrapServicesContainsTLDAndURLEntries(t *testing.T, embeddedInput []byte) {
	t.Helper()

	var bootstrap rdapbootstrap.RDAPBootstrap

	if err := json.Unmarshal(embeddedInput, &bootstrap); err != nil {
		t.Fatalf("failed to unmarshal DNS bootstrap: %v", err)
	}

	for i, service := range bootstrap.Services {
		t.Run(
			strings.Join(service.TLDs, "_"),
			func(t *testing.T) {
				if len(service.TLDs) == 0 {
					t.Errorf(
						"service %d contains no TLDs",
						i,
					)
				}

				if len(service.URLs) == 0 {
					t.Errorf(
						"service %d contains no URLs",
						i,
					)
				}

				for _, tld := range service.TLDs {
					if tld == "" {
						t.Errorf(
							"service %d contains an empty TLD",
							i,
						)
					}
				}

				for _, rawURL := range service.URLs {
					u, err := url.Parse(rawURL)
					if err != nil {
						t.Errorf(
							"service %d: invalid URL %q: %v",
							i,
							rawURL,
							err,
						)
						continue
					}

					if u.Scheme != "https" && u.Scheme != "http" {
						t.Errorf(
							"service %d: URL %q is not HTTP or HTTPS",
							i,
							rawURL,
						)
					}

					if u.Host == "" {
						t.Errorf(
							"service %d: URL %q has no host",
							i,
							rawURL,
						)
					}
				}
			},
		)
	}
}
