# Welcome to **dblab**

![dblab](https://raw.githubusercontent.com/danvergara/dblab/main/assets/gopher-dblab.png){ width="300" : .center }

Cross-platform, zero dependencies, terminal-based UI application for your databases.  

![integration tests](https://github.com/danvergara/dblab/actions/workflows/ci.yaml/badge.svg)  ![unit tests](https://github.com/danvergara/dblab/actions/workflows/test.yaml/badge.svg)  [![Release](https://img.shields.io/github/release/danvergara/dblab.svg?label=Release)](https://github.com/danvergara/dblab/releases)

---

**Documentation**: <a href="https://dblab.app" target="_blank">https://dblab.app</a>

**Source Code**: <a href="https://github.com/danvergara/dblab" target="_blank">https://github.com/danvergara/dblab</a>

---

## Overview

dblab is a fast and lightweight interactive terminal-based UI application for PostgreSQL, MySQL, and SQLite3,
written in Go and works on macOS, Linux, and Windows machines. The main idea behind using Go for backend development
is to utilize the ability of the compiler to produce zero-dependency binaries for
multiple platforms. dblab was created as an attempt to build a very simple and portable
application to work with local or remote PostgreSQL/MySQL/SQLite3/Oracle/SQL Server databases.
  

## Features

  * Cross-platform support for macOS/Linux/Windows (32/64-bit)  
  * Simple installation (distributed as a single binary)  
  * Zero dependencies.  
  * Vim-style query editor backed by a real modal-editing engine ([goeditor](https://github.com/ionut-t/goeditor)): normal/insert modes, word and line motions, undo/redo, visual mode selection, and in-buffer search, on top of the line-oriented editing commands.  
  * Multi-query execution: write multiple SQL statements separated by `;` and run them concurrently with results in separate tabs.  
  * Single-query execution: execute only the query on the current cursor line with `ctrl+r`, without running other statements in the editor.  
  * Cell inspection with text and JSON panels: append `| text` or `| json` to a single-column query to inspect large text values or formatted/highlighted JSON documents in a dedicated scrollable panel instead of a table cell.  
  * Connection profiles with secure credential storage in the OS keyring.  
  * Query history: executed queries are automatically saved and can be browsed or re-used from a searchable list.  
  * Read-only mode: use `--readonly` to prevent accidental writes by forcing the database session into read-only mode (PostgreSQL, MySQL, SQLite, Oracle, and SQL Server).  
  * Schema switching: press `ctrl+s` to pick the active schema from a filterable list without restarting the app (PostgreSQL and Oracle, when no schema was pinned at startup); the active schema is always shown in the status bar.  
  * Built-in help modal: press `?` to display a help overlay showing all available key bindings; press `Esc` to dismiss it.  
  * Full-screen mode: press `alt+f` to expand the focused query editor or result set panel to fill the terminal; press `Esc` to exit.  
  * Customizable themes: choose from `cyberpunk` (default), `catppuccin`, `tokyonight`, `gruvbox`, `nord`, `dracula`, `monokai`, and `onedark` using the `--theme` flag or configuration file.  
  * Customizable icons: customize the sidebar tree icons for databases, schemas, tables, and views in `.dblab.yaml` (using Nerd Font glyphs, emojis, or plain text) and load them with the `--icons` flag.  

## Installation

A single binary handles every supported client — CGO is not required, including for SQLite3.

### Homebrew installation

It works with Linux, too.

```{ .sh .copy }
brew install --cask danvergara/tools/dblab
```

Or

```{ .sh .copy }
brew tap danvergara/tools
brew install --cask dblab
```

### Manual Binary Installation
The binaries are compatible with Linux, macOS, and Windows.  
You can manually download and install the binary release from [the release page](https://github.com/danvergara/dblab/releases).

### Automated installation/update
> Don't forget to always verify what you're piping into bash

Install the binary using our bash script:

```{ .sh .copy }
curl https://raw.githubusercontent.com/danvergara/dblab/master/scripts/install_update_linux.sh | bash
```

