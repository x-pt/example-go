# Usage Guide for example-go

`example-go` is a Cobra-based Go CLI scaffold. Running the
binary without arguments prints the application name and version.

## Run locally

```bash
make run
```

## Build and run the binary

```bash
make build
./bin/example-go
```

## Configuration

The root command accepts `--config <path>` for an explicit configuration file.
Without it, Viper searches the platform user config directory
(`os.UserConfigDir()`) under `example-go/config.yaml`, then
`./config/config.yaml`. A missing configuration file is not an error; defaults
are used instead.

Configuration keys use the `EXAMPLE_GO_`
environment prefix with `.` and `-` replaced by `_`. For example,
`EXAMPLE_GO_APP_NAME` overrides
`app.name` in the config file. The root command prints the configured
`app.name` followed by the version.

## Commands and packages

Create new Cobra commands in `internal/cli/` and attach them to the root
command returned by `NewRootCmd`. Keep reusable packages under `internal/`.
The executable entry point stays in `cmd/example-go/main.go`;
`internal/cli` owns command behavior so it can be tested without calling
`os.Exit`.
