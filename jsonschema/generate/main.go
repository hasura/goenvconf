// Command generate writes jsonschema/goenvconf.schema.json with the JSON schemas of all goenvconf types.
// Run it from the repository root with ./jsonschema/build.sh.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	goenvconfschema "github.com/hasura/goenvconf/jsonschema"
)

func main() {
	err := writeDocument()
	if err != nil {
		panic(fmt.Errorf("failed to write jsonschema for goenvconf: %w", err))
	}
}

func writeDocument() error {
	buffer := new(bytes.Buffer)
	enc := json.NewEncoder(buffer)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")

	err := enc.Encode(goenvconfschema.Document())
	if err != nil {
		return err
	}

	return os.WriteFile( //nolint:gosec
		filepath.Join("jsonschema", "goenvconf.schema.json"),
		buffer.Bytes(), 0o644, //nolint:mnd
	)
}
