// Copyright 2026 Adam Chalkley
//
// https://github.com/atc0005/rdapbootstrap-testing
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.
//
// Code in this file inspired by or generated with the help of Google Gemini.

// Tool used to generate custom release notes for changes to the bundled copy
// of the RDAP Bootstrap Service Registry for Domain Name Space file.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/atc0005/rdapbootstrap-testing"
)

// type rdapBootstrap struct {
// 	Services []serviceEntry `json:"services"`
// }
//
// type serviceEntry struct {
// 	TLDs []string
// 	URLs []string
// }

// func (s *serviceEntry) UnmarshalJSON(data []byte) error {
// 	var raw []json.RawMessage
// 	if err := json.Unmarshal(data, &raw); err != nil {
// 		return err
// 	}
// 	if len(raw) != 2 {
// 		return fmt.Errorf("expected 2-element service entry, got %d", len(raw))
// 	}
// 	if err := json.Unmarshal(raw[0], &s.TLDs); err != nil {
// 		return err
// 	}
// 	if err := json.Unmarshal(raw[1], &s.URLs); err != nil {
// 		return err
// 	}
// 	return nil
// }

type endpointChange struct {
	TLD     string
	Added   []string
	Removed []string
}

func normalizeTLD(tld string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(tld)), ".")
}

func loadTLDEndpoints(path string) (map[string]map[string]struct{}, error) {
	data, err := os.ReadFile(path) //nolint:gosec // this runs as a job with fixed arguments
	if err != nil {
		return nil, err
	}

	// var doc rdapBootstrap
	var doc rdapbootstrap.RDAPBootstrap
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.Services == nil {
		return nil, fmt.Errorf("%s does not contain a 'services' array", path)
	}

	mapping := make(map[string]map[string]struct{})
	for _, entry := range doc.Services {
		cleanURLs := make([]string, 0, len(entry.URLs))
		for _, u := range entry.URLs {
			trimmed := strings.TrimSpace(u)
			if trimmed != "" {
				cleanURLs = append(cleanURLs, trimmed)
			}
		}

		for _, rawTLD := range entry.TLDs {
			tld := normalizeTLD(rawTLD)
			if tld == "" {
				continue
			}
			if _, ok := mapping[tld]; !ok {
				mapping[tld] = make(map[string]struct{})
			}
			for _, u := range cleanURLs {
				mapping[tld][u] = struct{}{}
			}
		}
	}

	return mapping, nil
}

func sortedKeys(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func setsEqual(a, b map[string]struct{}) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if _, ok := b[k]; !ok {
			return false
		}
	}
	return true
}

func setDiff(from, to map[string]struct{}) []string {
	var diff []string
	for k := range from {
		if _, ok := to[k]; !ok {
			diff = append(diff, k)
		}
	}
	slices.Sort(diff)
	return diff
}

func formatBacktickList(items []string) string {
	quoted := make([]string, len(items))
	for i, item := range items {
		quoted[i] = "`" + item + "`"
	}
	return strings.Join(quoted, ", ")
}

func buildReleaseNotes(prevMap, currMap map[string]map[string]struct{}, title string) string {
	var addedTLDs []string
	for tld := range currMap {
		if _, exists := prevMap[tld]; !exists {
			addedTLDs = append(addedTLDs, tld)
		}
	}
	slices.Sort(addedTLDs)

	var removedTLDs []string
	for tld := range prevMap {
		if _, exists := currMap[tld]; !exists {
			removedTLDs = append(removedTLDs, tld)
		}
	}
	slices.Sort(removedTLDs)

	var commonTLDs []string
	for tld := range prevMap {
		if _, exists := currMap[tld]; exists {
			commonTLDs = append(commonTLDs, tld)
		}
	}
	slices.Sort(commonTLDs)

	var endpointChanges []endpointChange
	for _, tld := range commonTLDs {
		prevURLs := prevMap[tld]
		currURLs := currMap[tld]
		if !setsEqual(prevURLs, currURLs) {
			endpointChanges = append(endpointChanges, endpointChange{
				TLD:     tld,
				Added:   setDiff(currURLs, prevURLs),
				Removed: setDiff(prevURLs, currURLs),
			})
		}
	}

	delta := len(currMap) - len(prevMap)
	var b strings.Builder

	fmt.Fprint(&b, "<!-- markdownlint-disable MD041 -->\n\n")
	fmt.Fprintf(&b, "## %s\n\n", title)
	fmt.Fprintf(&b, "- **Total TLDs:** %d → %d (%+d)\n", len(prevMap), len(currMap), delta)
	fmt.Fprintf(&b, "- **Added TLDs:** %d\n", len(addedTLDs))
	fmt.Fprintf(&b, "- **Removed TLDs:** %d\n", len(removedTLDs))
	fmt.Fprintf(&b, "- **Updated Endpoints:** %d\n", len(endpointChanges))

	if len(addedTLDs) > 0 {
		b.WriteString("\n### Added TLDs\n\n")
		for _, tld := range addedTLDs {
			urls := formatBacktickList(sortedKeys(currMap[tld]))
			fmt.Fprintf(&b, "- .%s → %s\n", tld, urls)
		}
	}

	if len(removedTLDs) > 0 {
		b.WriteString("\n### Removed TLDs\n\n")
		for _, tld := range removedTLDs {
			urls := formatBacktickList(sortedKeys(prevMap[tld]))
			fmt.Fprintf(&b, "- .%s (was %s)\n", tld, urls)
		}
	}

	if len(endpointChanges) > 0 {
		b.WriteString("\n### Updated RDAP Endpoints\n\n")
		for _, ch := range endpointChanges {
			var parts []string
			if len(ch.Added) > 0 {
				parts = append(parts, "added "+formatBacktickList(ch.Added))
			}
			if len(ch.Removed) > 0 {
				parts = append(parts, "removed "+formatBacktickList(ch.Removed))
			}
			fmt.Fprintf(&b, "- .%s: %s\n", ch.TLD, strings.Join(parts, "; "))
		}
	}

	if len(addedTLDs) == 0 && len(removedTLDs) == 0 && len(endpointChanges) == 0 {
		b.WriteString("\n_No TLD or RDAP endpoint changes detected._\n")
	}

	return b.String()
}

func run(prevPath, currPath, title, outPath string) error {
	prevMap, err := loadTLDEndpoints(prevPath)
	if err != nil {
		return err
	}
	currMap, err := loadTLDEndpoints(currPath)
	if err != nil {
		return err
	}

	notes := buildReleaseNotes(prevMap, currMap, title)

	if outPath != "" {
		return os.WriteFile(outPath, []byte(notes), 0o600)
	}
	_, err = os.Stdout.WriteString(notes)
	return err
}

func main() {
	title := flag.String("title", "IANA RDAP DNS Bootstrap Changes", "Release section heading")
	outPath := flag.String("o", "", "Optional output Markdown file (defaults to stdout)")
	flag.Parse()

	if flag.NArg() != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s [--title \"...\"] [-o release-notes.md] <previous.json> <current.json>\n", os.Args[0])
		os.Exit(2)
	}

	if err := run(flag.Arg(0), flag.Arg(1), *title, *outPath); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
