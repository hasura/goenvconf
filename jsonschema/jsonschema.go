// Package jsonschema provides JSON schemas of goenvconf types for [github.com/invopop/jsonschema].
//
// The goenvconf types have no jsonschema struct tags. Set [Mapper] to the reflector to generate their schemas:
//
//	reflector := &jsonschema.Reflector{
//		Mapper: goenvconfschema.Mapper,
//	}
package jsonschema

import (
	"reflect"

	"github.com/hasura/goenvconf"
	"github.com/invopop/jsonschema"
)

// SchemaID is the ID of the JSON schema document with the definitions of all goenvconf types.
const SchemaID = "https://github.com/hasura/goenvconf/jsonschema"

// DurationPattern is the regular expression of duration strings in the format of time.ParseDuration.
const DurationPattern = `^[-+]?(0|((\d+(\.\d*)?|\.\d+)(ns|us|µs|μs|ms|s|m|h))+)$`

const (
	valueDescription    = "Default literal value if the env is empty"
	variableDescription = "Environment variable to be evaluated"
)

const (
	typeString  = "string"
	typeInteger = "integer"
	typeNumber  = "number"
	typeBoolean = "boolean"
	typeArray   = "array"
	typeObject  = "object"
)

// definition is the JSON schema definition of a goenvconf type.
type definition struct {
	name  string
	build func() *jsonschema.Schema
}

// definitions is the read-only registry of the JSON schemas of goenvconf types.
var definitions = map[reflect.Type]definition{ //nolint:gochecknoglobals
	reflect.TypeFor[goenvconf.EnvString](): {
		name:  "EnvString",
		build: envSchema("a string", stringSchema),
	},
	reflect.TypeFor[goenvconf.EnvInt](): {
		name:  "EnvInt",
		build: envSchema("an integer", integerSchema),
	},
	reflect.TypeFor[goenvconf.EnvFloat](): {
		name:  "EnvFloat",
		build: envSchema("a floating-point number", numberSchema),
	},
	reflect.TypeFor[goenvconf.EnvBool](): {
		name:  "EnvBool",
		build: envSchema("a boolean", booleanSchema),
	},
	reflect.TypeFor[goenvconf.EnvDuration](): {
		name:  "EnvDuration",
		build: envSchema("a duration", durationSchema),
	},
	reflect.TypeFor[goenvconf.EnvUUID](): {
		name:  "EnvUUID",
		build: envSchema("a UUID", uuidSchema),
	},
	reflect.TypeFor[goenvconf.EnvStringSlice](): {
		name:  "EnvStringSlice",
		build: envSchema("a string slice", arraySchema(stringSchema)),
	},
	reflect.TypeFor[goenvconf.EnvIntSlice](): {
		name:  "EnvIntSlice",
		build: envSchema("an integer slice", arraySchema(integerSchema)),
	},
	reflect.TypeFor[goenvconf.EnvFloatSlice](): {
		name:  "EnvFloatSlice",
		build: envSchema("a floating-point number slice", arraySchema(numberSchema)),
	},
	reflect.TypeFor[goenvconf.EnvBoolSlice](): {
		name:  "EnvBoolSlice",
		build: envSchema("a boolean slice", arraySchema(booleanSchema)),
	},
	reflect.TypeFor[goenvconf.EnvMapString](): {
		name:  "EnvMapString",
		build: envSchema("a string map", mapSchema(stringSchema)),
	},
	reflect.TypeFor[goenvconf.EnvMapInt](): {
		name:  "EnvMapInt",
		build: envSchema("an integer map", mapSchema(integerSchema)),
	},
	reflect.TypeFor[goenvconf.EnvMapFloat](): {
		name:  "EnvMapFloat",
		build: envSchema("a floating-point number map", mapSchema(numberSchema)),
	},
	reflect.TypeFor[goenvconf.EnvMapBool](): {
		name:  "EnvMapBool",
		build: envSchema("a boolean map", mapSchema(booleanSchema)),
	},
	reflect.TypeFor[goenvconf.EnvAny](): {
		name:  "EnvAny",
		build: envSchema("an arbitrary value", anySchema),
	},
	reflect.TypeFor[goenvconf.EnvJSON](): {
		name:  "EnvJSON",
		build: envSchema("a JSON value", anySchema),
	},
	reflect.TypeFor[goenvconf.ParseEnvError](): {
		name:  "ParseEnvError",
		build: parseEnvErrorSchema,
	},
}

// Mapper returns the JSON schema of a goenvconf type, or nil for other types.
// Use it as the Mapper of a [jsonschema.Reflector].
// It returns a new schema for each call, so the reflector can add field descriptions to it.
func Mapper(t reflect.Type) *jsonschema.Schema {
	def, ok := definitions[t]
	if !ok {
		return nil
	}

	return def.build()
}

// Definitions returns the JSON schemas of all goenvconf types, keyed by the type name.
func Definitions() jsonschema.Definitions {
	result := make(jsonschema.Definitions, len(definitions))

	for _, def := range definitions {
		result[def.name] = def.build()
	}

	return result
}

// Document returns the JSON schema document with the definitions of all goenvconf types.
// Other schemas can reference them, e.g. https://github.com/hasura/goenvconf/jsonschema#/$defs/EnvString.
func Document() *jsonschema.Schema {
	return &jsonschema.Schema{
		Version:     jsonschema.Version,
		ID:          SchemaID,
		Title:       "goenvconf",
		Description: "JSON schemas of configuration values from either a literal value or an environment variable.",
		Definitions: Definitions(),
	}
}

func envSchema(name string, valueSchema func() *jsonschema.Schema) func() *jsonschema.Schema {
	return func() *jsonschema.Schema {
		value := valueSchema()
		value.Description = valueDescription

		properties := jsonschema.NewProperties()
		properties.Set("value", value)
		properties.Set("env", &jsonschema.Schema{
			Type:        typeString,
			Description: variableDescription,
		})

		return &jsonschema.Schema{
			Type:        typeObject,
			Description: "Either " + name + " literal value or an environment variable reference.",
			Properties:  properties,
			AnyOf: []*jsonschema.Schema{
				{Required: []string{"value"}},
				{Required: []string{"env"}},
			},
			AdditionalProperties: jsonschema.FalseSchema,
		}
	}
}

func stringSchema() *jsonschema.Schema {
	return &jsonschema.Schema{Type: typeString}
}

func integerSchema() *jsonschema.Schema {
	return &jsonschema.Schema{Type: typeInteger}
}

func numberSchema() *jsonschema.Schema {
	return &jsonschema.Schema{Type: typeNumber}
}

func booleanSchema() *jsonschema.Schema {
	return &jsonschema.Schema{Type: typeBoolean}
}

func durationSchema() *jsonschema.Schema {
	return &jsonschema.Schema{
		AnyOf: []*jsonschema.Schema{
			{
				Type:        typeString,
				Pattern:     DurationPattern,
				Description: "Duration string, e.g. 300ms, 1.5h or 2h45m. Valid units are ns, us, ms, s, m, h",
			},
			{
				Type:        typeInteger,
				Description: "Duration in nanoseconds",
			},
		},
		Examples: []any{"30s", "1m30s", "2h45m"},
	}
}

func uuidSchema() *jsonschema.Schema {
	return &jsonschema.Schema{
		Type:   typeString,
		Format: "uuid",
	}
}

func anySchema() *jsonschema.Schema {
	return &jsonschema.Schema{}
}

func arraySchema(items func() *jsonschema.Schema) func() *jsonschema.Schema {
	return func() *jsonschema.Schema {
		return &jsonschema.Schema{
			Type:  typeArray,
			Items: items(),
		}
	}
}

func mapSchema(values func() *jsonschema.Schema) func() *jsonschema.Schema {
	return func() *jsonschema.Schema {
		return &jsonschema.Schema{
			Type:                 typeObject,
			AdditionalProperties: values(),
		}
	}
}

func parseEnvErrorSchema() *jsonschema.Schema {
	properties := jsonschema.NewProperties()
	properties.Set("code", &jsonschema.Schema{
		Type: typeString,
		Enum: []any{
			goenvconf.ErrCodeEmptyEnv,
			goenvconf.ErrCodeEmptyVar,
			goenvconf.ErrCodeParseEnvFailed,
		},
		Description: "Error code",
	})
	properties.Set("detail", &jsonschema.Schema{
		Type:        typeString,
		Description: "Error detail",
	})
	properties.Set("hint", &jsonschema.Schema{
		Type:        typeString,
		Description: "Hint to fix the error, e.g. the index of the slice item or the key of the map item",
	})

	return &jsonschema.Schema{
		Type:                 typeObject,
		Description:          "Detailed error of parsing an environment variable.",
		Properties:           properties,
		Required:             []string{"code", "detail"},
		AdditionalProperties: jsonschema.FalseSchema,
	}
}
