#!/bin/bash
# Generates jsonschema/goenvconf.schema.json. Run it from the repository root: ./jsonschema/build.sh
set -euo pipefail

cat <<< '
go 1.27

use (
	./
	./jsonschema
)' > go.work

trap 'rm -f go.work go.work.sum' EXIT

go run ./jsonschema/generate
