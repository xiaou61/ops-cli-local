# Local Ops CLI Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a local-first cross-platform operations CLI assistant that maps natural language to safe, explainable shell commands.

**Architecture:** The MVP uses Go standard library packages only. The CLI loads a local JSON command catalog, matches natural-language input to entries, renders parameterized commands, shows explanations and risk, and executes only after explicit confirmation.

**Tech Stack:** Go, JSON catalog, PowerShell/bash command execution, table-style terminal output.

---

### Task 1: Project Skeleton

**Files:**
- Create: `go.mod`
- Create: `cmd/ops/main.go`
- Create: `README.md`

**Steps:**
1. Create a Go module named `ops-cli`.
2. Add the CLI entrypoint under `cmd/ops`.
3. Document the first commands in `README.md`.
4. Verify later with `go test ./...`.

### Task 2: Command Catalog

**Files:**
- Create: `internal/catalog/catalog.go`
- Create: `internal/catalog/catalog_test.go`
- Create: `catalog/commands.json`

**Steps:**
1. Define command entry structs.
2. Load and validate JSON catalog files.
3. Add cross-platform sample commands for ports, processes, disk, and services.
4. Test valid loading and validation failure.

### Task 3: Assistant Matching

**Files:**
- Create: `internal/assistant/assistant.go`
- Create: `internal/assistant/assistant_test.go`

**Steps:**
1. Score catalog entries by intent keyword and platform.
2. Extract variables such as port numbers from user input.
3. Render `{{name}}` placeholders.
4. Test matching, rendering, and missing variable behavior.

### Task 4: Safety and Execution

**Files:**
- Create: `internal/safety/safety.go`
- Create: `internal/safety/safety_test.go`
- Create: `internal/executor/executor.go`

**Steps:**
1. Reject commands with unresolved placeholders.
2. Require confirmation before execution by default.
3. Execute through `powershell.exe` on Windows and `sh` on Unix-like systems.
4. Capture stdout, stderr, exit code, and timeout.

### Task 5: CLI UX

**Files:**
- Modify: `cmd/ops/main.go`
- Create: `internal/ui/ui.go`

**Steps:**
1. Implement `ask`, `list`, `explain`, and `version`.
2. Support flags: `--catalog`, `--platform`, `--run`, `--yes`, `--timeout`.
3. Print command explanations and safety messages in Chinese.
4. Verify manually after Go is installed.
