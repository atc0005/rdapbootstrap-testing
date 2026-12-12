// Copyright 2026 Adam Chalkley
//
// https://github.com/atc0005/rdapbootstrap-testing
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.

// Tool used to update bundled copies of the RDAP Bootstrap Service Registry
// for Domain Name Space (dns.json) file for Go applications that wish to use
// a cached copy of the file easily kept up to date using tools such as
// Dependabot.
package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const urlRDAPBootstrapServiceRegistryFile = "https://data.iana.org/rdap/dns.json"

const outputNewFilename = "dns-new.json"
const outputCurrentFilename = "dns-current.json"
const outputPreviousFilename = "dns-previous.json"

func main() {
	// Emulate returning exit code from main function by "queuing up" a
	// default exit code that matches expectations, but allow explicitly
	// setting the exit code in such a way that is compatible with using
	// deferred function calls throughout the application.
	var appExitCode int
	defer func(code *int) {
		var exitCode int
		if code != nil {
			exitCode = *code
		}
		os.Exit(exitCode)
	}(&appExitCode)

	log.Printf("Downloading RDAP Bootstrap file from %s as %s", urlRDAPBootstrapServiceRegistryFile, outputNewFilename)

	if err := downloadFile(urlRDAPBootstrapServiceRegistryFile, outputNewFilename); err != nil {
		log.Printf("Failed to download file %s: %v", outputNewFilename, err)

		appExitCode = 1
		return
	}

	log.Printf("Replacing %s file with %s", outputPreviousFilename, outputCurrentFilename)

	if err := os.Rename(outputCurrentFilename, outputPreviousFilename); err != nil {
		log.Printf("Failed to rename file %s to %s: %v", outputCurrentFilename, outputPreviousFilename, err)

		appExitCode = 1
		return
	}

	log.Printf("Replacing %s file with %s", outputCurrentFilename, outputNewFilename)

	if err := os.Rename(outputNewFilename, outputCurrentFilename); err != nil {
		log.Printf("Failed to rename file %s to %s: %v", outputCurrentFilename, outputPreviousFilename, err)

		appExitCode = 1
		return
	}
}

func downloadFile(url string, outputFilename string) error {
	c := &http.Client{Timeout: 1 * time.Minute}
	resp, err := c.Get(url)
	if err != nil {
		return err
	}

	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Print(err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf(
			"GET got %d: %v", resp.StatusCode, resp.Status,
		)
	}

	newFile, err := os.Create(filepath.Clean(outputFilename))
	if err != nil {
		return err
	}
	defer func() {
		if err := newFile.Close(); err != nil {
			// Ignore "file already closed" errors from our explicit file
			// close attempt at end of this function.
			if !errors.Is(err, os.ErrClosed) {
				log.Printf(
					"error occurred closing file %q: %v",
					outputFilename,
					err,
				)
			}
		}
	}()

	_, err = io.Copy(newFile, resp.Body)
	if err != nil {
		return err
	}

	return newFile.Close()
}
