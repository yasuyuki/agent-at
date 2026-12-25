# agent-at v0.4.0

Reservations can now run on Windows while you are signed out, and three defects
that stopped v0.3.0 reservations are fixed.

## Changes

- `--persist --logon password` runs a Windows job while its account is signed
  out, for example after a restart that stops at the sign-in screen. Registration
  asks for the Windows password once on the console and tries the logon, so a
  wrong password or a missing "Log on as a batch job" right is reported at once.
  Task Scheduler stores the password; agent-at does not. The default
  `--logon interactive` is unchanged.
- Codex wake requests are smaller on current Codex versions. Codex 0.179.0 adds
  subagent, image, sleep, permission and environment context by default; wake
  turns it off, cutting the measured request body from 23306 to 13648 bytes.

## Fixes

- **Linux:** a reservation registered but never ran when the folder holding
  agent-at had a space or similar character in its path.
- **Windows:** every reservation was refused in an elevated administrator
  terminal.
- **Windows:** registration could report a failure when Task Scheduler returned
  the start time in another notation or offset, for example on a PC set to UTC.

## Upgrading from v0.3.0

- Existing reservations keep working if you replace the executable at the same
  path. On Linux, first remove a reservation affected by the path defect with
  v0.3.0, because v0.4.0 does not recognize its unit file.
- If Windows still reports that a directory owner is not the current user, an
  elevated v0.3.0 run left `%LOCALAPPDATA%\agent-at` behind. It holds no usable
  reservations; delete that folder and register again.
- Changing the Windows password silently stops jobs registered with
  `--logon password`. Register them again after a change.
- Wake is verified with Codex 0.179.0 and Claude Code 2.1.355. An older Codex
  without the required options fails instead of loading normal settings.

## Downloads

| Asset | Contents |
| --- | --- |
| `agent-at-windows-x64.zip` | Windows x64, `dist/agent-at.exe` |
| `agent-at-linux-x64.tar.gz` | Linux x64, `dist/agent-at` |
| `agent-at-macos-x64.tar.gz` | macOS Intel, `dist/agent-at` |
| `agent-at-macos-arm64.tar.gz` | macOS Apple Silicon, `dist/agent-at` |
| `agent-at-source.zip` | Source at the tagged release commit |
| `SHA256SUMS` | SHA-256 checksums for archives and source-commit record |
| `SOURCE-COMMIT.txt` | Exact source commit |

Extract the archive before running. Keep the executable, installed agent CLI,
work directories and authentication paths stable while reservations exist.
The agent CLIs require their own installation and login. Windows binaries are
unsigned; macOS binaries are not Developer ID signed or notarized.

## Scheduling conditions and verification limits

The PC must be awake at the scheduled time. Windows does not catch up after
power-off or sleep. Linux needs a running systemd user manager and may deliver
late after suspend. macOS needs a GUI login domain and an unchanged time zone,
and may catch up at login or resume within the same year.

CI runs real one-time jobs with a local stand-in agent in Windows Task Scheduler,
a Linux systemd user manager and launchd on an Intel Mac, and runs signed-out
Windows jobs as an account that has never signed in. Not verified: a PC restart
before the scheduled time, a locked screen, suspend, Apple Silicon, macOS
Keychain access, and Microsoft or domain accounts with `--logon password`.

See the [English README](https://github.com/yasuyuki/agent-at/blob/v0.4.0/README.md),
[Japanese README](https://github.com/yasuyuki/agent-at/blob/v0.4.0/README.ja.md), and
[verification record](https://github.com/yasuyuki/agent-at/blob/v0.4.0/docs/VERIFICATION.md).
