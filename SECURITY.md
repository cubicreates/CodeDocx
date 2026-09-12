# Security Policy for CodeDocx

The CodeDocx architecture executes local user code, manages subprocess trees, and writes documents to workspace roots. Security, isolation, and sandboxing are critical priorities.

---

## Supported Versions

We release security updates and patches for the following versions:

| Version | Supported          |
| ------- | ------------------ |
| 1.x.x   | :white_check_mark: |
| < 1.0.0 | :x:                |

---

## Core Security Tenets of CodeDocx

1. **Local-First & Air-Gapped:** CodeDocx operates completely on-device. Source code, execution logs, and rendered outputs are never transmitted over the internet.
2. **No Shell Injections:** The Go supervisor explicitly prohibits calling `/bin/sh -c` or `cmd.exe /c` with concatenated user strings. All compiler and interpreter invocations pass through discrete argument arrays.
3. **Execution Timeouts & Sandboxing:** Uncontrolled loops or resource bombs (`while(1)`, fork bombs) are throttled via mandatory timeouts (default: 10s) and killed via negative PID signal propagation (`SIGKILL`).
4. **Loopback-Only Headless Automation:** Headless browser automation (`chromedp`) is strictly constrained to loopback interfaces (`localhost`, `127.0.0.1`, `0.0.0.0`, `*.local`) to prevent Server-Side Request Forgery (SSRF).

---

## Reporting a Vulnerability

**Please do not report security vulnerabilities through public GitHub issues.**

If you discover a security vulnerability in CodeDocx, report it privately:
* **Email:** `security@codedocx.dev`
* **PGP Key Fingerprint:** `4A89 B12E 993C D201 88FA  012B EF71 3320 C19D 8421`

### What to Include in Your Report
To help us triage and resolve the issue quickly, please provide:
* Description of the vulnerability and attack vector.
* Proof of concept (PoC) script, malicious source sample, or reproduction steps.
* Affected platform (Linux, macOS, Windows) and architecture (x86_64, ARM64).
* Potential impact of the issue.

### Our Response Timeline
* **Initial Acknowledgment:** Within 48 hours of receipt.
* **Triage & Reproduction Status:** Within 5 business days.
* **Fix & Coordinated Disclosure:** We aim to release patches within 14 business days of verification. Coordinated public disclosure will follow after users have had time to update.

---

## Responsible Disclosure & Bounty
We appreciate the efforts of security researchers in keeping open-source developer tooling safe. While we do not operate a commercial bug bounty program, recognized researchers who report verified, critical security flaws will be credited in our Release Notes and Security Hall of Fame.
