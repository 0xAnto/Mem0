# mem0 — Terminal Knowledge Memory for Developers & AI Agents

## 1. Vision

**mem0** is a macOS-first terminal tool that lets developers and AI coding agents quickly log mistakes, fixes, ideas, and implementation plans without leaving the terminal.

The goal is to create a **fast developer memory system** so when the same bug, idea, or task appears again it can be retrieved instantly.

Design principles

- extremely fast CLI workflow
- zero friction note capture
- searchable developer knowledge
- structured metadata + tags
- safe logging with secret redaction
- local first

---

# 2. Primary Use Cases

## Error Fix Logging

Developers or AI agents log bug fixes.

```
mem0 new "fix ECONNRESET reconnect loop" --lang ts --error ECONNRESET --folder trading-engine
```

Later when the error appears again:

```
mem0 search ECONNRESET
```

mem0 returns the previous fix instantly.

---

## Quick Idea Capture

Capture ideas without switching apps.

```
mem0 new "add close button at top right" --ui
```

---

## Implementation Plans

Save architecture or coding plans.

```
mem0 new "perp dex liquidation redesign" --design --move
```

---

## AI Agent Logging

AI coding tools can automatically log solutions.

```
mem0 new "fix rust borrow checker in orderbook" --lang rust --error borrow-checker
```

---

# 3. Core Features

## Instant Note Creation

Fast CLI note creation.

```
mem0 new "message" --tag
```

Target latency

```
<20ms
```

---

## Structured Metadata

Each note stores:

```
id
title
content
tags
language
folder
error
created_at
fingerprint
```

Example

```
fix ECONNRESET reconnect loop
lang: typescript
folder: trading-engine
error: ECONNRESET
```

---

## Fast Search

Search supports

- text
- tags
- language
- folder
- error type

Examples

```
mem0 search ECONNRESET
mem0 search "borrow checker"
mem0 search --lang rust
```

Target performance

```
<50ms for 50k notes
```

---

## Tag System

Flexible tags using flags.

Examples

```
--ui
--rust
--move
--trading
--idea
--bug
```

---

## CLI Sharing

Share notes directly from terminal.

```
mem0 share 42
```

Output formats

- markdown
- json
- clipboard

Clipboard uses macOS

```
pbcopy
```

---

## Error Fingerprinting

mem0 detects recurring bugs by generating a fingerprint from stable error components.

Example fingerprint inputs

```
error type
function name
module
language
```

Example fingerprint

```
ECONNRESET + reconnectSocket + websocket
```

This allows mem0 to suggest previous fixes when the same issue appears again.

---

## Secret Protection

Before saving notes mem0 scans for secrets.

Detected patterns include

- private keys
- API keys
- JWT tokens
- wallet keys

Example

```
sk-xxxx
```

Stored as

```
[REDACTED_SECRET]
```

Strict mode can block saving secrets entirely.

---

# 4. Storage Design

mem0 stores data locally.

Directory

```
~/.mem0/
```

Structure

```
.mem0

mem0.db
config.toml
```

---

# 5. Database Schema

Database: SQLite

### notes

```
id
title
content
language
folder
error
fingerprint
created_at
```

### tags

```
note_id
tag
```

### notes_fts

FTS5 full text index

```
title
content
error
```

---

# 6. Search Engine

mem0 uses **SQLite FTS5** for full text search.

Capabilities

- fast string search
- metadata filtering
- tag filtering

Example query flow

```
FTS search
   → metadata filter
   → return ranked results
```

Performance

```
10k notes → ~5ms
100k notes → ~20ms
```

---

# 7. System Architecture

```

mem0 CLI
   |
command parser
   |
command router
   |
services
   |---- note service
   |---- search service
   |---- tag service
   |---- fingerprint service
   |---- security sanitizer
   |
SQLite database
   |---- notes
   |---- tags
   |---- notes_fts

```

---

# 8. Security Layer

Before writing any note

```
CLI input
   |
secret detection
   |
redaction
   |
database write
```

Share command also performs sanitization.

---

# 9. Technology Stack

Language

**Go**

Reasons

- fast startup
- single binary
- strong CLI ecosystem

---

CLI framework

```
cobra
```

---

Database

```
sqlite + fts5
```

---

macOS integration

```
pbcopy
```

---

Packaging

```
homebrew
```

---

# 10. Performance Targets

Startup

```
<10ms
```

Note creation

```
<20ms
```

Search

```
<50ms
```

Binary size

```
<15MB
```

---

# 11. Implementation Phases

## Phase 1 — Core CLI

Build

- mem0 new
- mem0 search
- mem0 list
- sqlite storage

Timeline

```
1 week
```

---

## Phase 2 — Metadata + Tags

Add

- tags
- language
- error
- folder

Timeline

```
1 week
```

---

## Phase 3 — Fast Search

Add

- SQLite FTS
- tag filtering
- metadata filtering

Timeline

```
1 week
```

---

## Phase 4 — Sharing

Add

```
mem0 share
```

Outputs

- markdown
- json
- clipboard

Timeline

```
3 days
```

---

## Phase 5 — Error Fingerprinting

Add

- fingerprint generation
- fingerprint search

Timeline

```
4 days
```

---

## Phase 6 — Security Layer

Add

- secret detection
- redaction
- strict mode

Timeline

```
3 days
```

---

# 12. Example Workflow

Log bug fix

```
mem0 new "fix liquidation overflow" --lang move --error overflow
```

Search later

```
mem0 search overflow
```

Share note

```
mem0 share 14
```

---

# 13. Success Metrics

- note capture speed
- search latency
- retrieval usefulness
- developer adoption
