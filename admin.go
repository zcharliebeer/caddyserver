package main

import "sync"

// configMu serializes configuration mutations to prevent race conditions.
var configMu sync.Mutex

// handleConfig is a placeholder for the actual admin config handler.
func handleConfig() {
	configMu.Lock()
	defer configMu.Unlock()
	// Read-Modify-Write cycle goes here
}