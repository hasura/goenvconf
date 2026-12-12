# AGENTS.md

Go library of configuration types that hold either a literal `value` or an environment variable name `env`. See [README.md](README.md) for the user-facing behaviour, which must stay in sync with the code.

## Commands

```sh
go test -race ./...                                    # root module
golangci-lint run ./...                                # root module, strict config in .golangci.yml
(cd jsonschema && go vet ./... && golangci-lint run ./...)
./jsonschema/build.sh                                  # regenerate jsonschema/goenvconf.schema.json, run from the repo root
```

Go 1.27 is required: the code uses the `uuid` standard package, `new(expr)` and `errors.AsType`.

## Layout

- Root module `github.com/hasura/goenvconf`: no dependencies, keep it that way.
  - `environment.go`: `EnvString`, `EnvInt`, `EnvBool`, `EnvFloat`. `duration.go`, `uuid.go`: `EnvDuration`, `EnvUUID`.
  - `slice.go`, `map.go`, `any.go`, `json.go`: slice, map, `EnvAny`, `EnvJSON` types.
  - `utils.go`: string parsers (`Parse*FromString`), `equalVariable`, number detection for `EnvAny`.
  - `error.go`: `ParseEnvError`, error codes, `newParseVariableError`, `withVariableName`.
- `jsonschema/`: separate module `github.com/hasura/goenvconf/jsonschema` with `Mapper`, `Definitions` and `Document` for `github.com/invopop/jsonschema`. `generate/main.go` writes `goenvconf.schema.json`. It uses `replace github.com/hasura/goenvconf => ../`.

## Conventions

- Each type repeats the same methods: constructors `NewEnvX`, `NewEnvXValue`, `NewEnvXVariable`, and `IsZero`, `Equal`, `Get`, `GetCustom`, and `GetOrDefault` for scalars. Keep the duplication. Do not replace it with a shared generic resolver struct: the maintainer rejected that because of the extra struct.
- Struct tags are `json`, `mapstructure` and `yaml` only. No `jsonschema` tags: schemas live in `jsonschema/jsonschema.go`. A new type needs a definition there, a regenerated schema file, and a README row.
- `Get` and `GetCustom` of the same type must behave the same. `GetCustom` treats a `nil` error as "variable set" and `ErrEnvironmentVariableValueRequired` as "variable not set".
- Error messages must never contain the value of an environment variable, because it may be a secret. Wrap the underlying error as the cause, and print only its reason (`causeMessage` strips `*strconv.NumError` values). `time.ParseDuration` errors contain the value, so they are not wrapped.
- Trim spaces of env values for all types except `EnvString`, `EnvStringSlice` and `EnvMapString`.
- Tests use the helpers in `environment_test.go`: `assertNilError`, `assertErrorContains`, `assertDeepEqual`, `toPtr`, `mockGetEnvFunc`. `mockGetEnvFunc` returns `("", nil)` for unknown keys, which means "set but empty". Use `GetOSEnv` to test a variable that is not set.

## Intentional behaviour

These differences between types are decided, not bugs:

- `EnvString` uses the literal value only if the variable is not set. A variable set to `""` returns `""`.
- Scalars, `EnvDuration` and `EnvUUID` fall back to the literal value when the variable is empty, then return an `EmptyVar` error.
- Slices fall back to the literal value, then to an empty slice if the variable is set.
- Maps, `EnvAny` and `EnvJSON` never return `EmptyEnv` or `EmptyVar` errors: they return the literal value, which may be `nil`.
- `Equal` treats an empty variable name as unset, and an empty slice or map as `nil`.
- `EnvDuration.Value` is `*time.Duration` with custom `MarshalJSON`/`UnmarshalJSON`, so JSON uses duration strings such as `"1m30s"` and also accepts integer nanoseconds. `EnvUUID.Value` is `*uuid.UUID`, which is encoded as a string by its text methods. mapstructure users need decode hooks for both.

## Workflow

- Commit only when asked. The maintainer often commits changes themselves.
- CI (`.github/workflows/test.yaml`) runs on pull requests and pushes to `main`. It formats, vets, lints and tests the root module, vets and lints the jsonschema module, and fails if `./jsonschema/build.sh` changes the committed schema file.
- Release the root module before the jsonschema module, then update the required version in `jsonschema/go.mod`.
