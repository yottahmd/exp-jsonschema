package main

import (
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
)

// This example demonstrates how to define a JSON schema, validate JSON data and Go maps against it, and apply defaults.

/*
Expected output:

=== JSON Validation ===
JSON validation successful
Validation error: validating root: validating /properties/items: type: not-an-array has type "string", want "array"

=== Map Validation ===
Map validation successful
Validation error: validating root: validating /properties/items: type: not-an-array has type "string", want "array"

=== Default Values ===
After applying defaults -> DefaultValue.txt
*/

func main() {
	resolved, err := testSchema.Resolve(nil)
	if err != nil {
		panic(err)
	}

	validJSON := `{
		"date_input": "2023-10-05",
		"target_file": "https://example.com/file.txt",
		"items": ["item1", "item2", "item3"]
	}`

	invalidJSON := `{
		"date_input": "invalid-date",
		"target_file": "invalid-uri",
		"items": "not-an-array"
	}`

	fmt.Println("=== JSON Validation ===")
	validateJSON(resolved, validJSON)
	validateJSON(resolved, invalidJSON)

	fmt.Println("\n=== Map Validation ===")
	validMap := map[string]any{
		"date_input":  "2023-10-05",
		"target_file": "https://example.com/file.txt",
		"items":       []string{"item1", "item2", "item3"},
	}

	invalidMap := map[string]any{
		"date_input":  "invalid-date",
		"target_file": "invalid-uri",
		"items":       "not-an-array",
	}

	validateMap(resolved, validMap)
	validateMap(resolved, invalidMap)

	fmt.Println("\n=== Default Values ===")
	withoutTargetFile := map[string]any{
		"date_input": "2023-10-05",
		"items":      []string{"item1", "item2"},
	}

	resolved.ApplyDefaults(&withoutTargetFile)
	fmt.Printf("After applying defaults -> %+v\n", withoutTargetFile["target_file"])
}

func validateJSON(resolved *jsonschema.Resolved, jsonData string) {
	var instance any
	if err := json.Unmarshal([]byte(jsonData), &instance); err != nil {
		panic(err)
	}

	if err := resolved.Validate(instance); err != nil {
		fmt.Printf("Validation error: %v\n", err)
	} else {
		fmt.Println("JSON validation successful")
	}
}

func validateMap(resolved *jsonschema.Resolved, data map[string]any) {
	if err := resolved.Validate(data); err != nil {
		fmt.Printf("Validation error: %v\n", err)
	} else {
		fmt.Println("Map validation successful")
	}
}

var testSchema = &jsonschema.Schema{
	Type: "object",
	Properties: map[string]*jsonschema.Schema{
		"date_input": {
			Type:   "string",
			Format: "date",
		},
		"target_file": {
			Type:    "string",
			Format:  "uri",
			Default: []byte(`"DefaultValue.txt"`),
		},
		"items": {
			Type: "array",
			Items: &jsonschema.Schema{
				Type: "string",
			},
		},
	},
	Required: []string{"date_input", "items"},
}
