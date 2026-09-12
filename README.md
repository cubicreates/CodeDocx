<div align="center">

# CodeDocx

**Automated Multi-Runtime IDE Extension & Assignment Report Compiler**

[![CI Pipeline](https://github.com/codedocx/codedocx/actions/workflows/ci.yml/badge.svg)](https://github.com/codedocx/codedocx/actions)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Open VSX](https://img.shields.io/badge/Open%20VSX-Registry-purple.svg)](https://open-vsx.org)
[![VS Code Marketplace](https://img.shields.io/badge/VS%20Code-Marketplace-blue.svg)](https://marketplace.visualstudio.com)
[![Rust Core](https://img.shields.io/badge/Engine-Rust-orange.svg)](https://www.rust-lang.org)
[![Go Supervisor](https://img.shields.io/badge/Supervisor-Go-00ADD8.svg)](https://go.dev)

<p align="center">
  <b>Eliminate piecemeal screenshots and manual document assembly.</b><br>
  Execute code, capture terminal outputs, plots, and UI states, then compile them into clean, editable <code>.docx</code> lab reports in one click.
</p>

</div>

---

## The Problem

Engineering students, teaching assistants, and developers documenting code spend hours on a repetitive, tedious cycle for every assignment or lab report:
1. Copy code into a screenshot tool (like CodeSnap or Ray.so) to get syntax highlighting.
2. Run code in a console, open an OS snipping tool, and screenshot the terminal output.
3. If Matplotlib or a GUI is used, wait for the window, screenshot it, and crop the borders.
4. If testing mobile or web, fight with emulator windows or browser devtools.
5. Paste 3–4 disjointed images into Microsoft Word or Google Docs, battle margin shifts, fix misaligned tables, and re-type the student name and roll number.

**CodeDocx eliminates this manual workflow entirely.**

---

## What CodeDocx Does

CodeDocx hooks directly into your editor or runs as a standalone CLI. With a single command, it:
* **Tokenizes Active Code:** Generates vector-sharp, syntax-highlighted code cards rendered at 300 DPI with macOS-style window frames.
* **Safely Executes Code:** Compiles and executes C, C++, Java, Python, Go, Rust, or JavaScript in the background with strict timeout limits and safe memory guards.
* **Captures Execution Outputs:** Grabs standard output (`stdout`), errors (`stderr`), and execution durations without switching windows.
* **Intercepts Matplotlib & Data Science Plots:** Automatically hooks `plt.show()` to export high-resolution plot images silently without GUI window lag.
* **Extracts Jupyter Notebooks (`.ipynb`):** Directly parses notebooks, transforming Markdown cells into text, code cells into syntax cards, Base64 PNGs into figures, and Pandas tables into editable Word tables.
* **Automates Headless Web & Mobile Previews:**
  * Uses headless Chrome DevTools Protocol to snap web forms before and after user input submission.
  * Emulates mobile viewports (Pixel/iPhone) and captures physical phone framebuffers via Android Debug Bridge (`adb`).
* **Outputs Native `.docx`:** Assembles all assets into an editable OpenXML (`.docx`) file written directly adjacent to your source file.

---

## Architectural Overview

CodeDocx is designed using a decoupled multi-language pipeline:

```text
┌─────────────────────────────────────────────────────────────┐
│                      Editor Surface                         │
│           (VS Code / VSCodium / Cursor Extension)           │
│                      [TypeScript]                           │
└──────────────────────────────┬──────────────────────────────┘
                               │ JSON Stdio RPC
                               ▼
┌─────────────────────────────────────────────────────────────┐
│                   Supervisor & Automation                   │
│         (Subprocess Isolation, CDP, ADB, Form AST)          │
│                            [Go]                             │
└──────────────────────────────┬──────────────────────────────┘
                               │ Structured Data Buffer
                               ▼
┌─────────────────────────────────────────────────────────────┐
│                Document & Rendering Engine                  │
│       (Syntect Tokenizer, Resvg Engine, docx-rs)            │
│                           [Rust]                            │
└──────────────────────────────┬──────────────────────────────┘
                               │
                               ▼
                   [ Solution_Assignment.docx ]
```

---

## Quick Start

### Installation

#### 1. VS Code / VSCodium Extension
Install directly from the marketplace:
* **VS Code Marketplace:** Search for `CodeDocx`
* **Open VSX (VSCodium, Gitpod, Cursor):** Search for `CodeDocx`

#### 2. Standalone CLI (macOS, Linux, Windows)
```bash
# Via Homebrew (macOS / Linux)
brew install codedocx/tap/codedocx

# Via Go Install
go install github.com/codedocx/codedocx-cli@latest

# Via Cargo (Core Engine)
cargo install codedocx-core
```

---

## Usage

### Inside VS Code / VSCodium

1. Open any source file (e.g., `BinarySearchTree.cpp`, `pipeline.py`, or `analysis.ipynb`).
2. Press `Ctrl+Alt+D` (Windows/Linux) or `Cmd+Alt+D` (macOS).
3. Select your output requirements:
   * **Run & Capture:** Automatically executes code and attaches output.
   * **Custom Inputs:** Prompts for test inputs before running.
   * **Code Only:** Compiles clean syntax snapshot without execution.
4. The compiled `.docx` file appears immediately in your file tree:
```text
my-project/
├── BinarySearchTree.cpp
└── BinarySearchTree_Report.docx
```

### Via Standalone CLI

```bash
# Compile a C++ file with auto-execution
codedocx run ./dsa/Graph.cpp --output ./reports/Graph_Report.docx

# Compile a Python Data Science script with plot capture
codedocx run ./models/train.py --capture-plots --metadata "Name=Adit Ghosh,Roll=2026CS01"

# Compile an entire Jupyter Notebook to an editable document
codedocx notebook ./notebooks/EDA.ipynb --format academic
```

---

## Configuration (`.codedocx.json`)

Customize document layout, fonts, and academic headers at the project root:

```json
{
  "$schema": "https://codedocx.dev/schemas/template.schema.json",
  "templateName": "University Lab Submission",
  "author": "Adit Ghosh",
  "styling": {
    "fontFamily": "Times New Roman",
    "primaryColor": "003366",
    "codeTheme": "Dracula",
    "pageMargins": {
      "top": 1440,
      "bottom": 1440,
      "left": 1440,
      "right": 1440
    }
  },
  "metadata": {
    "institution": "Department of Computer Science & Engineering",
    "studentName": "Adit Ghosh",
    "rollNumber": "2026-CS-1092",
    "subject": "Design & Analysis of Algorithms Lab",
    "semester": "IV"
  },
  "blocks": [
    { "type": "header" },
    { "type": "metadata_table" },
    { "type": "section", "title": "Aim & Objective" },
    { "type": "code_snapshot", "windowChrome": true, "lineNumbers": true },
    { "type": "execution_output", "theme": "terminal_dark" },
    { "type": "plot_gallery" }
  ]
}
```

---

## Language & Runtime Support

| Ecosystem | Target Extensions | Execution Strategy | Output Captured |
| --- | --- | --- | --- |
| **C / C++** | `.c`, `.cpp`, `.cc` | `gcc` / `g++` via isolated runner | `stdout`, `stderr`, execution time |
| **Python** | `.py` | `python3` with `MPLBACKEND=Agg` | Console logs, Matplotlib/Seaborn 300 DPI plots |
| **Jupyter** | `.ipynb` | Native JSON Schema Parsing | Formatted text, code cells, Base64 PNGs, DataFrame tables |
| **Java** | `.java` | `javac` & `java` runtime sandbox | `stdout`, `stderr`, exceptions |
| **Go** | `.go` | `go run` | Formatted output and benchmark data |
| **Web Apps** | `.html`, `.tsx`, `.jsx` | Headless Chrome (CDP) | Empty state, form-filled state, authenticated state |
| **Mobile** | `.tsx` (React Native), `.dart` | Web Viewport Emulation / `adb` | Mobile screen capture inside vector device frame |

---

## Contributing

We welcome contributions from developers worldwide. Please review our [Contributing Guide](CONTRIBUTING.md) and [Code of Conduct](CODE_OF_CONDUCT.md) before submitting Pull Requests.

---

## License

CodeDocx is open-source software licensed under the [MIT License](LICENSE).
