# goenvconf

A reusable Go library for configuration values that come either from a literal value or from an environment variable.

```sh
go get github.com/hasura/goenvconf
```

Requires Go 1.27 or later.

## Usage

Each type holds an optional literal `value` and an optional environment variable name `env`. The environment variable takes precedence, and the literal value is the default.

```yaml
port:
  env: PORT
  value: 8080
timeout:
  value: 30s
allowedOrigins:
  env: ALLOWED_ORIGINS
```

```go
type Config struct {
	Port           goenvconf.EnvInt         `json:"port"           yaml:"port"`
	Timeout        goenvconf.EnvDuration    `json:"timeout"        yaml:"timeout"`
	AllowedOrigins goenvconf.EnvStringSlice `json:"allowedOrigins" yaml:"allowedOrigins"`
}

port, err := config.Port.Get()
timeout, err := config.Timeout.GetOrDefault(10 * time.Second)
```

Values can also be built in code:

```go
goenvconf.NewEnvInt("PORT", 8080)        // env with a default value
goenvconf.NewEnvIntValue(8080)           // literal value only
goenvconf.NewEnvIntVariable("PORT")      // env only
```

### Types

| Type | Result | Environment variable format |
|---|---|---|
| `EnvString` | `string` | any text, kept as is |
| `EnvInt` | `int64` | `42` |
| `EnvFloat` | `float64` | `1.5` |
| `EnvBool` | `bool` | `true`, `false`, `1`, `0`, `t`, `f` (see [strconv.ParseBool](https://pkg.go.dev/strconv#ParseBool)) |
| `EnvDuration` | `time.Duration` | `300ms`, `1.5h`, `2h45m` (see [time.ParseDuration](https://pkg.go.dev/time#ParseDuration)) |
| `EnvUUID` | `uuid.UUID` | `123e4567-e89b-12d3-a456-426614174000` (see [uuid.Parse](https://pkg.go.dev/uuid#Parse)) |
| `EnvStringSlice` | `[]string` | `a,b,c` |
| `EnvIntSlice` | `[]int64` | `1,2,3` |
| `EnvFloatSlice` | `[]float64` | `1.5,2.5` |
| `EnvBoolSlice` | `[]bool` | `true,false` |
| `EnvMapString` | `map[string]string` | `key1=value1;key2=value2` |
| `EnvMapInt` | `map[string]int64` | `a=1;b=2` |
| `EnvMapFloat` | `map[string]float64` | `a=1.5;b=2` |
| `EnvMapBool` | `map[string]bool` | `a=true;b=false` |
| `EnvAny` | `any` | a JSON value, or plain text (see below) |
| `EnvJSON` | `any` | a JSON value |

The literal values of `EnvDuration` and `EnvUUID` are written in the same format in config files, e.g. `value: 30s`:

- JSON: `EnvDuration` reads and writes duration strings, and also reads integers as nanoseconds. `EnvUUID` reads and writes UUID strings.
- YAML: `gopkg.in/yaml.v3`, `github.com/goccy/go-yaml` and `sigs.k8s.io/yaml` decode both natively.
- mapstructure: enable the `mapstructure.StringToTimeDurationHookFunc` and `mapstructure.TextUnmarshallerHookFunc` decode hooks. Viper enables only the first one by default.

### Parsing rules

- Spaces around values are trimmed for all types except `EnvString`, `EnvStringSlice` and `EnvMapString`, which keep the text as is.
- Slice items are separated by `,`.
- Map items are separated by `;`. Only the first `=` of an item separates the key from the value, so values may contain `=`. Empty items, e.g. from a trailing `;`, are ignored.
- `EnvAny` decodes `null`, `true`, `false`, numbers in JSON syntax, and text starting with `"`, `{` or `[` as JSON. Any other text is returned as a string. Integers are decoded as `int64`, other numbers as `float64`. Integers with leading zeros such as `007` stay strings.

### Resolution rules

When the environment variable is not set, every type uses its literal value. When the variable is set but empty, the behaviour depends on the type:

| Type | Variable set but empty | Neither variable nor literal value has a value |
|---|---|---|
| `EnvString` | returns `""`, the literal value is not used | `EmptyVar` error |
| `EnvInt`, `EnvFloat`, `EnvBool`, `EnvDuration`, `EnvUUID` | uses the literal value | `EmptyVar` error |
| Slices | uses the literal value, or an empty slice if there is none | `EmptyVar` error |
| Maps, `EnvAny`, `EnvJSON` | uses the literal value, which may be `nil` | returns `nil` without an error |

If neither `env` nor `value` is configured at all, `Get` returns an `EmptyEnv` error, except for maps, `EnvAny` and `EnvJSON`, which return `nil`.

`GetOrDefault`, available on `EnvString`, `EnvInt`, `EnvFloat`, `EnvBool`, `EnvDuration` and `EnvUUID`, returns the given default instead of an `EmptyVar` error. `EnvString.GetOrDefault` also returns the default for an empty result.

### Custom environment sources

`GetCustom` reads variables with a `GetEnvFunc` instead of the OS environment, for example from a secret store:

```go
value, err := config.Port.GetCustom(func(name string) (string, error) {
	value, ok := secrets[name]
	if !ok {
		return "", goenvconf.ErrEnvironmentVariableValueRequired
	}

	return value, nil
})
```

The function returns `ErrEnvironmentVariableValueRequired` if the variable is not set, and a `nil` error if it is set, even to an empty string. Any other error is returned by `GetCustom` as is. `GetOSEnv` implements it with the OS environment.

### Errors

Errors are `ParseEnvError` values with one of these codes:

| Code | Meaning |
|---|---|
| `EmptyEnv` (`ErrCodeEmptyEnv`) | neither `env` nor `value` is configured. Matches `ErrEnvironmentValueRequired` with `errors.Is`. |
| `EmptyVar` (`ErrCodeEmptyVar`) | the variable has no value and there is no literal value. Matches `ErrEnvironmentVariableValueRequired` with `errors.Is`. |
| `ParseEnvFailed` (`ErrCodeParseEnvFailed`) | the value cannot be parsed. |

Parse errors name the variable and give the reason, but never include the value itself, so secrets do not leak into logs:

```text
ParseEnvFailed: failed to parse PORT: invalid integer value: invalid syntax
ParseEnvFailed: failed to parse ORIGINS_LIMITS: invalid integer map syntax: invalid syntax. Hint: a
```

The `Hint` is the index of the slice item, or the key or index of the map item, that cannot be parsed. The underlying error, such as a `*strconv.NumError` or a `*json.SyntaxError`, is available with `errors.Is` and `errors.As`.

### Comparing values

`Equal` compares both the variable name and the literal value. An empty variable name equals an unset one, and an empty slice or map equals a `nil` one. `IsZero` reports whether neither `env` nor `value` is configured.

## JSON schema

The types have no `jsonschema` struct tags. Their JSON schemas are defined in the separate `github.com/hasura/goenvconf/jsonschema` module, so this module has no dependencies.

To generate schemas of your own config with [invopop/jsonschema](https://github.com/invopop/jsonschema), set its `Mapper`:

```go
import (
	goenvconfschema "github.com/hasura/goenvconf/jsonschema"
	"github.com/invopop/jsonschema"
)

reflector := &jsonschema.Reflector{
	Mapper: goenvconfschema.Mapper,
}
schema := reflector.Reflect(&Config{})
```

If the reflector already has a `Mapper`, call `goenvconfschema.Mapper` from it first.

The reflector replaces the description of each config field with the field's own description from its `jsonschema` tag or Go comment, so describe the fields of your config struct.

The definitions of all types are also published in [jsonschema/goenvconf.schema.json](jsonschema/goenvconf.schema.json), with the ID `https://github.com/hasura/goenvconf/jsonschema`. Other schemas can reference them, e.g. `https://github.com/hasura/goenvconf/jsonschema#/$defs/EnvString`.

## Development

The repository has two Go modules:

- `github.com/hasura/goenvconf` in the root directory, with no dependencies.
- `github.com/hasura/goenvconf/jsonschema` in the [jsonschema](jsonschema) directory, which depends on the root module through a local `replace` directive.

Run the checks of both modules:

```sh
go test -race ./...
golangci-lint run ./...
(cd jsonschema && go vet ./... && golangci-lint run ./...)
```

After changing a type or its schema in [jsonschema/jsonschema.go](jsonschema/jsonschema.go), regenerate the schema file from the repository root and commit it:

```sh
./jsonschema/build.sh
```

The script creates a temporary `go.work` with both modules and removes it afterwards. CI regenerates the file and fails if it differs from the committed one.

To release, tag the root module first, e.g. `v0.8.0`. Then update the required `github.com/hasura/goenvconf` version in [jsonschema/go.mod](jsonschema/go.mod) and tag the jsonschema module with its directory prefix, e.g. `jsonschema/v0.1.0`. Users of the jsonschema module get the required root version, because they ignore the `replace` directive.

## License

See [LICENSE](LICENSE).
