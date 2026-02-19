# funm

Find and optionally remove cache directories and build artifacts.

## Install

```bash
go install .
```

## Usage

```bash
funm [path]     # scan current directory (or path)
funm -all       # delete all matches (prompts for confirmation)
funm -old       # delete only matches older than 30 days (prompts for confirmation)
```

## What it finds

**Directories:** `node_modules`, `target`, `dist`, `build`, `Caches`, `DerivedData`, `.cache`, `.gradle`, `.npm`, `.yarn`, `Pods`, `.next`, `.nuxt`, `.parcel-cache`, `.turbo`, `__MACOSX`, `.Spotlight-V100`, `.fseventsd`, `.TemporaryItems`, `.Trashes`, `.cargo`

**Files:** `.DS_Store`, `.eslintcache`, `.stylelintcache`

## Build

```bash
go build -o funm .
```
