# Suger Go SDK Development Guide

## Project Overview

The Suger Go SDK is an auto-generated client library for the Suger API, built using OpenAPI Generator from a specification that is itself generated from [marketplace-service](https://github.com/sugerio/marketplace-service).

## How to generate the code

### Step1: Updates OpenAPI spec to latest

```bash
./update-openapi.sh
```

### Step2: Regenerates Go SDK from OpenAPI spec
```bash
./regenerate.sh
```
Or, to use a different version
```bash
./regenerate.sh --version xxx
```

`update-openapi.sh` builds the spec from marketplace-service source (`GO_SERVER_PATH`,
default `../marketplace-service`); it needs go, swag v2, python3 and docker.
`regenerate.sh` runs openapi-generator v7.20.0 in docker (or `OPENAPI_GENERATOR`).

### Step3: Remove files the generator no longer produces
The generator does not delete files for operations or models that left the spec, and it
never overwrites a test file that already exists.
- Code and docs: delete every file listed in the previous `.openapi-generator/FILES`
  but not the new one.
- Tests: everything under `test/api_*_test.go` is a generated stub (each case calls
  `t.Skip`). Delete them all before regenerating so they match the current API;
  otherwise stubs for removed methods stop the `test` package from compiling.
  Hand-written tests (`test/regression_enum_values_test.go`) are not generated; keep them.

Then run `go mod tidy` (the generated `go.mod` has no requirements, but the tests need
testify), `go build ./... && go vet ./...` and `go test ./...`.
