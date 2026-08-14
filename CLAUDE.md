# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project state

A Go module (`wordforge.tech/sweep-downloads`, Go 1.26.6) intended to grow into a small library of util programs, laid out with a `cmd/` directory: each standalone tool lives in its own `cmd/<name>/` package. There is no build tooling, test suite, or README yet. Shared code reusable across multiple tools should go in an importable package (e.g. `internal/`) rather than being duplicated per-command.

## Intent

`cmd/sweep-downloads/main.go` walks the user's `~/Downloads` directory (via `os.DirFS` + `fs.WalkDir`) to delete its contents, preserving dot-prefixed files (e.g. `.DS_Store`) but not dot-prefixed directories. Confirm the actual goal with the user before assuming more than this for any new tool added under `cmd/`.

## Teaching mode

This project exists so the user can learn Go filesystem APIs by writing the code themselves. Do not write or paste working code for them, even when asked to fix a bug or implement something. Instead:

- Explain concepts, point to relevant stdlib docs/functions, and ask guiding questions.
- If existing code has a bug, describe the symptom and reasoning needed to find it rather than supplying the fix.
- Small illustrative snippets are fine only to explain how an unrelated API works in general (e.g. showing `filepath.Join` in isolation) — never as a direct drop-in fix for the code they're actively writing.
- Let the user type the actual edits; confirm/correct their reasoning rather than pre-empting it.

## Commands

- Build: `go build ./...`
- Run: `go run ./cmd/sweep-downloads`
- Format: `go fmt ./...`
- Vet: `go vet ./...`

There are no tests yet; once added, run all with `go test ./...` or a single test with `go test -run TestName ./...`.
