package main

import (
	"os"
	"strings"
	"testing"
)

// TestGoTypeToTS verifies the type mapping logic using a table-driven approach.
func TestGoTypeToTS(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"Primitive Int", "int", "number"},
		{"Primitive Float", "float64", "number"},
		{"Primitive String", "string", "string"},
		{"Primitive Bool", "bool", "boolean"},
		{"Slice", "[]int", "number[]"},
		{"Pointer", "*string", "string"},
		{"Complex Map", "map[string]int", "Record<string, any>"},
		{"Time", "time.Time", "string"},
		{"Channel", "chan int", "any"},
		{"Struct Pointer Slice", "[]*User", "User[]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := goTypeToTS(tt.input); got != tt.want {
				t.Errorf("goTypeToTS(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// TestParseTsgo performs an integration test on the parsing engine.
// It creates a temporary .tsgo file, runs the parser, and asserts the extracted data.
func TestParseTsgo(t *testing.T) {
	// Mock content mimicking a real .tsgo file
	mockContent := `
package main

import (
	"fmt"
)

client import (
	"react"
	"framer-motion"
)

type UserData struct {
	ID    int    "json:id"
	Name  string "json:name"
	Admin bool
}

client func UserCard(props { name: string }) {
	return <div>{props.name}</div>
}

func Dashboard() Page {
	return Page{Title: "Test"}
}
`
	// Create temporary file
	tmpFile, err := os.CreateTemp("", "test_*.tsgo")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(mockContent)); err != nil {
		t.Fatalf("Failed to write mock content: %v", err)
	}
	tmpFile.Close()

	// Initialize UI (spinner) to prevent nil pointer dereference during logging
	initUI()

	// Execute Parser
	pf := ParseTsgo(tmpFile.Name())

	// Assertions
	t.Run("Entry Point Detection", func(t *testing.T) {
		if pf.EntryPoint != "Dashboard" {
			t.Errorf("Expected entry point 'Dashboard', got %q", pf.EntryPoint)
		}
	})

	t.Run("TS Interfaces Generation", func(t *testing.T) {
		if len(pf.TSInterfaces) == 0 {
			t.Fatal("Expected TS interfaces, got none")
		}

		// Check if fields were parsed correctly
		output := pf.TSInterfaces[0]
		checks := []string{
			"export interface UserData",
			"id: number;",
			"name: string;",
			"Admin: boolean;", // Default tag behavior
		}

		for _, check := range checks {
			if !strings.Contains(output, check) {
				t.Errorf("Interface output missing expected substring: %q", check)
			}
		}
	})

	t.Run("Client Imports", func(t *testing.T) {
		foundReact := false
		for _, imp := range pf.TSImports {
			if strings.Contains(imp, "import React from 'react'") {
				foundReact = true
			}
		}
		if !foundReact {
			t.Error("Failed to parse special case 'react' import")
		}
	})

	t.Run("Client Components", func(t *testing.T) {
		if len(pf.ClientComponents) != 1 || pf.ClientComponents[0] != "UserCard" {
			t.Errorf("Expected client component 'UserCard', got %v", pf.ClientComponents)
		}

		// Check if TS function body was extracted
		if len(pf.TSFunctions) == 0 || !strings.Contains(pf.TSFunctions[0], "export const UserCard") {
			t.Error("Failed to extract TypeScript function body")
		}
	})
}
