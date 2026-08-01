# unUI CLI

The unUI CLI turns natural-language interface requests into evidence-backed
design guidance that developers and coding agents can use to build better user
interfaces. Learn more at the official [unui.cc](https://unui.cc/).

## Install

On macOS or Linux, download and run the official installer:

```sh
curl -fsSL https://unui.cc/install.sh | sh
```

The installer skips an already current verified installation. Use
`sh -s -- --force` after the pipe to reinstall the same version.

Alternatively, install the cross-platform npm package:

```sh
npm install --global @unix/unui
```

## Quick start

After installing the CLI, log in once and install the bundled skill for your
coding agent:

```sh
unui auth login
unui skill update
```

The login command opens a browser authorization page. After approval,
`unui skill update` creates or replaces the skill included in the CLI source
and release.
Run it once after every CLI installation or update. `unui ask` remains
unavailable until the bundled skill has been verified for the running CLI
version.
One device can stay authorized per account; a successful login automatically
signs out the previous device.

Use `$unui` in Codex or `/unui` in Claude Code and Cursor for later interface
tasks. The skill calls `unui ask` and applies the returned Evidence Pack.

## Local themes

The bundled skill uses a local theme only when the target project does not
already provide an established Tailwind CSS theme. Inspect the built-in default
theme and list the available themes with:

```sh
unui theme show
unui theme list
unui theme why
```

Create an editable fork of the built-in `default` theme, then activate it when
it is ready:

```sh
unui theme new
unui theme activate --name warm-gray
```

Theme names contain lowercase letters separated by single hyphens. Custom
themes are stored under `~/.unui/themes`; `default` is built into the CLI and
cannot be removed. If an active custom theme file is deleted manually,
`unui theme show` continues with the built-in default while the other theme
commands preserve and report the missing configured name.

Advanced users who configure unsupported or custom agents manually can print
the bundled skill without installing it:

```sh
unui skill show
```

The command explains the manual-installation responsibility and asks for
confirmation. Use `-Y` or `--yes` to confirm non-interactively. A successful
`unui skill show` marks the skill as verified for the running CLI version.

## CI and agents

Add `--json` when CI or a coding agent needs machine-readable output:

```sh
unui auth show --json
unui skill update --client codex --json
unui ask "Build a dense SaaS billing settings page" --json
```

JSON mode writes one versioned document to stdout:

```json
{
  "schemaVersion": "1",
  "ok": true,
  "exitCode": 0,
  "data": {},
  "error": null
}
```

If you are an agent setting up unUI, visit <https://unui.cc/setup.txt> to learn
the complete setup workflow.

## Update and uninstall

Check the latest GitHub Release and show the matching update command when a
newer version is available:

```sh
unui update
unui skill update
```

If the installed version is current, unUI reports that it is already up to
date. When an update is available, npm installations print the matching
package-manager command and script installations print the official installer
command. Run the printed update command after `unui update` exits.

`unui uninstall` prints the package-manager removal command for npm
installations. Verified `install.sh` installations can remove themselves after
confirmation, while Windows installations print a PowerShell removal command.
