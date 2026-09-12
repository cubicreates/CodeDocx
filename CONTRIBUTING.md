# Contributing to CodeDocx

Thank you for your interest in contributing to CodeDocx! We are building the definitive open-source developer documentation compiler, and we welcome contributions across our Rust core, Go supervisor, TypeScript extension, and documentation.

---

## Code of Conduct
By participating in this project, you agree to abide by our [Code of Conduct](CODE_OF_CONDUCT.md). Please report unacceptable behavior to `conduct@codedocx.dev`.

---

## Architecture Overview
Before submitting code, please understand the three-tier architecture:
1. **`core-rust/`**: Handles syntax tokenization (`syntect`), SVG-to-PNG rasterization (`resvg`), and OpenXML Word file generation (`docx-rs`). All code must be strictly memory-safe and zero-warning.
2. **`supervisor-go/`**: Handles process trees, compilation invocations, execution timeouts, Chrome DevTools Protocol (`chromedp`), Android Debug Bridge (`adb`), and command-line interfaces.
3. **`extension-ts/`**: The VS Code / VSCodium / Cursor extension UI layer. Communicates with the supervisor via stdio JSON.

---

## Local Development Setup

### Prerequisites
* **Rust:** Stable toolchain (`rustup default stable`, 1.78+)
* **Go:** 1.22+ installed
* **Node.js:** v20.x or higher with `npm`
* **VS Code:** For launching the Extension Development Host
* **Platform Dependencies:**
  * Linux: `libfontconfig1-dev`, `build-essential`

### 1. Clone the Repository
```bash
git clone https://github.com/codedocx/codedocx.git
cd codedocx
```

### 2. Build the Rust Core

```bash
cd core-rust
cargo build --release
cargo test
cd ..
```

### 3. Build the Go Supervisor

```bash
cd supervisor-go
go build -o ../bin/codedocx-cli main.go
go test ./...
cd ..
```

### 4. Build and Test the VS Code Extension

```bash
cd extension-ts
npm install
npm run build
```

Press `F5` inside VS Code to launch the Extension Development Host with CodeDocx loaded.

---

## Development Guidelines

### Rust Guidelines (`core-rust`)

* Write idiomatic Rust. Run `cargo fmt` and `cargo clippy -- -D warnings` before committing.
* Avoid `unsafe` code blocks. If `unsafe` is strictly required for FFI, provide a comprehensive safety explanation comment.
* Avoid heavy runtime panics. Use `Result<T, CodeDocxError>` for all fallible operations.

### Go Guidelines (`supervisor-go`)

* Adhere to standard Go conventions. Run `gofmt -s -w .` and `golangci-lint run`.
* Never execute unsanitized string commands using an arbitrary shell wrapper. Always pass commands as argument arrays to `exec.CommandContext`.
* Always enforce process group cancellation to avoid zombie child processes:
```go
cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
```

### TypeScript Guidelines (`extension-ts`)

* Use TypeScript in strict mode (`"strict": true` in `tsconfig.json`).
* Do not use `any`. Define strong interfaces for all IPC communication between the extension and CLI.
* Run `npm run lint` and `npm test` before pushing.

---

## Pull Request Process

1. **Fork the Repository:** Create a feature branch (`git checkout -b feat/my-new-feature`).
2. **Commit Changes:** Use conventional commit messages:
   * `feat: add support for Rust file execution in supervisor`
   * `fix: handle empty cells in Jupyter notebook parser`
   * `docs: update .codedocx.json schema specification`
3. **Add Tests:** Ensure unit tests cover any new parsing, execution, or rendering logic.
4. **Run Full Test Suite:**
```bash
make test-all
```
5. **Open a PR:** Open a Pull Request against the `main` branch with a clear description of the problem solved, architectural changes, and testing evidence (screenshots or CLI output logs).

---

## Questions & Support

Join our community discussions on GitHub Discussions or ping the maintainers at `dev@codedocx.dev`.
