---
scope: primitive
prerequisites: []
sub_guides: []
tags: [cli, cobra, testing, architecture]
---

# Testable Cobra Output Channels and Exit Interception

CLI applications written in Go frequently fail unit testability when subcommands write directly to `os.Stdout` via `fmt.Printf` or terminate the process mid-test via `os.Exit(1)`. In `cmd/root.go` and `cmd/testhelpers_test.go`, `qst` enforces three architectural patterns that make every CLI command 100% deterministic and unit-testable in-process.

## Standardized Cobra Output Streams

Every command in `cmd/` routes user-facing output exclusively through Cobra's bound `io.Writer` streams:
* **Standard Output**: `cmd.Printf(...)` and `cmd.Println(...)`.
* **Error Diagnostics**: `cmd.PrintErrf(...)` and `cmd.PrintErrln(...)`.

In `cmd/testhelpers_test.go`, `executeCommandWithExit` binds both streams to in-memory writers via `rootCmd.SetOut` and `rootCmd.SetErr` to inspect exact command output.

## Process Exit Interception (`exitFunc`)

`cmd/root.go` defines a package-level replaceable exit hook:

```go
var exitFunc = os.Exit
```

When a command returns a validation or I/O error, its `runWithExit` wrapper prints the error and calls `exitFunc(1)`. During unit tests, `executeCommandWithExit` swaps `exitFunc` with a closure that records the exit code without terminating the `go test` runner process.

## Flag and Context State Resetting

Because `rootCmd` and its subcommands are package-level singletons in `cmd/`, flag mutations and command contexts persist across consecutive `rootCmd.ExecuteContext(ctx)` calls in the same test binary. `resetCommandTree` explicitly resets every flag (`f.Changed = false`, `f.Value.Set(f.DefValue)`) and propagates `c.SetContext(ctx)` across all subcommands before each test invocation.
