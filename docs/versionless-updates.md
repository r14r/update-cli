---
layout: single
title: Versionless repositories and release-free updates
permalink: /versionless-updates/
---

# Optional repository deployment modes

Use `--skip-version-missing` to initialize or update a Git repository without a tracked `VERSION` file:

```bash
u init --repo r14r/ai-creative-studio --skip-version-missing
```

By default, missing `VERSION` is an error. When explicitly enabled, Update CLI generates a synthetic `VERSION` **in the isolated release snapshot**, not in the original repository checkout. It uses configured `source.version` when available; otherwise `0.0.0`. Invalid *existing* VERSION files remain an error. Normal downgrade rules continue to apply.

Persist the choice for future updates using `u config --set use-releases=no` (or `yes`). This writes `useReleases: false` (or `true`) into `.update-cli/config.json`. Alternatively, add `update.useReleases: false` in `update-cli.yaml`, which has priority over the runtime JSON configuration. The default is `true`; the existing `--no-releases` flag still forces release-free staging for an individual command.\n\nUse `--no-releases` to install to `current/` without creating or activating a versioned `release/<version>/` copy:

```bash
u init --repo r14r/ai-creative-studio --skip-version-missing --no-releases
u update --no-releases --skip-version-missing
```

The updater still builds a **temporary staging candidate** and protects `current/` with the existing transaction snapshot and recovery machinery. Existing release directories are not automatically deleted. These flags are per invocation and do not silently change other update commands.

## Project file checks

From the repository root, `just doctor` and `just check` verify `VERSION` and `update-cli.yaml`. Add `--fix` to create missing files:

```bash
just doctor --fix
just check --fix
```

The fixer prefers `current/VERSION`, then `src/VERSION`, and otherwise writes `0.0.0`. It creates a minimal schemaVersion 2 manifest with the project name and slug. It does **not** overwrite invalid existing files, invent workflow commands, or automatically generate a version commit in the source Git repository.

`just check` additionally runs formatting, vet, unit tests and race tests. `just doctor` subsequently executes the native doctor checks, including its pre-existing `--fix` behavior.
