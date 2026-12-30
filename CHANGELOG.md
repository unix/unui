# Changelog

Notable changes to the unUI CLI are recorded here. Maintain this file when
preparing a release; GoReleaser generates GitHub Release notes from commits
between version tags.

## Unreleased

## v0.6.1 - 2026-12-30

- Check npm first for the latest stable version in `unui update`. Fall back to
  GitHub if npm takes longer than five seconds or returns unusable metadata.

## v0.5.1 - 2026-07-29

- Remove the redundant `unui config path` command because `unui config show`
  already reports the configuration file path.
- Align short and long option prefixes consistently in command help output.

## v0.5.0 - 2026-07-29

- Align `unui ask` with the service evidence limit by accepting one to five
  references and using four by default.
- Let development builds use the bundled skill without overwriting persisted
  verification for released CLI versions.
- Streamline the bundled skill around compact queries, the strongest matching
  structural reference, and focused visual and behavioral evidence.

## v0.4.0 - 2026-07-28

- Require the bundled skill to be updated or manually verified after each CLI
  installation or update before `unui ask` can run.
- Add guarded interactive output for `unui skill show`, with explicit
  confirmation and non-interactive `--yes` support.
- Preserve registry and skill verification settings independently when
  updating CLI configuration.
- Expand the bundled skill with evidence confidence, synthesis, and visual
  verification guidance.

## v0.3.1 - 2026-07-25

- Map design evidence timeouts and oversized queries to stable, actionable CLI
  errors.
- Keep unUI design evidence queries concise, focused, and within API limits
  while retaining the complete task locally.

## v0.3.0 - 2026-07-20

- Avoid changing persisted configuration, credential, and lock file modes
  during normal CLI access.
- Isolate saved device credentials by configured API environment and migrate
  existing flat credentials when they are next updated.
- Keep configured API endpoints out of routine command output and diagnostics;
  retain explicit access through `config get --registry`.
- Use conventional, default-safe `[y/N]` confirmations for logout and
  uninstall.
- Add safe local CLI link tasks for development.
