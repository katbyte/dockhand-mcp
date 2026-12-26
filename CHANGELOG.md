# Changelog

## Unreleased

### Added

- **`--ask` asks you before each change.** Beside `--enable-write`, each change and removal waits for your yes at the client.

### Changed

- **Built on go-kt 0.12.1 and pandorest 0.19.0.** Over HTTP it also serves clients on the newest MCP version.
- **One settings file, in your home folder.** Breaking: one in the current folder is no longer read; `--config` names another.
- **A name in the settings file that is no setting stops the start.** Before, it did nothing.
- **`LOG` works in the settings file,** and `--log` on the command line.
- **`--read-only` is gone.** Breaking: drop it, as every tool only reads unless `--enable-write` is given.

### Fixed

- **A mistyped settings line is no longer logged.** The error names the file, not the line, which may hold a key.

## 0.4.0 (2026-12-20)

### Added

- **Long lists can be read a page at a time.** Pass an answer's `next_offset` as `offset` for the next.

### Changed

- **The server holds over a quarter less memory idle.** Built on go-kt 0.9.9 and pandorest 0.17.0.
- **A big vulnerability export takes 4 MB to answer, not 60.**
- **A change that clears a value is one save**, so it can no longer end half done.
- **Go client: the extra calls for clearing a value are gone.** A change sends an empty text, a 0 or a null itself.

## 0.3.0 (2026-12-12)

### Changed

- **The licence is now AGPL-3.0.** Anyone who runs a changed copy for others over a network must share their changes.
- **Built with Go 1.27.5, which closes a hole that let a forged certificate pass as real.**
- **The Go client types the theme settings.** Learned from a live Dockhand; built on pandorest 0.15.0.

## 0.2.0 (2026-10-13)

### Added

- 22 tools for Dockhand's backups, in a group of their own (`backups`): where backups are kept, what is backed up and when, what was taken, and getting it back
- run a backup now or stop one, with how it went answered or followed as a job
- look into a snapshot before trusting it: its files, what changed since the one before, and one file read or saved
- restore to where it was, to a folder or to other volumes; replacing what is there asks to be confirmed, and nothing is started afterwards unless asked
- check, prune and repair a destination, and change its password
- the Go client knows what every backup call answers

## 0.1.0 (2026-10-12)

First release: an MCP server, a command-line tool and a Go client for Dockhand.

### Added

- 203 tools for everything a Dockhand manages; the 21 that show what runs where and audit it load by default, and nothing that writes or deletes is on until switched on
- audits that look for problems across every host: what is broken now, what nothing checks, what would not come back after a reboot, what has updates or known vulnerabilities, what was given too much of its host, and what is left over; one call counts them all
- see every Docker host and every container on it, find the ones that are not right, and read their logs
- start, stop, restart, make, change and remove containers, and look inside them: files, processes, what they use
- compose stacks: read, check, make, change, bring up, take down, move and remove, with each deploy's output kept
- stacks deployed from a git repository, with the credentials and repositories they are fetched with
- images, volumes and networks: list, inspect, pull, push, copy, export, remove and prune
- keep containers on current images: what has something newer, update one, and set or stop a schedule
- registries, notifications, schedules, tags, labels, icons, templates and config sets
- vulnerability scans: scan an image or a whole host, read the findings, export them
- users, the login, single sign-on, API tokens and agent tokens
- secret stores a stack's secrets are loaded from, so their values sit in no file
- Dockhand's own settings, whether a newer Dockhand is out, and its licence
- tools come in groups, so a client loads only the ones it needs
- anything that changes or deletes can first say what it would do, and the risky ones ask to be confirmed
- secrets are hidden in every answer unless asked for
- dates are answered in one form, UTC to the second
- slow work runs in the background and can be followed or cancelled
- works with a Dockhand whose login is on, with an API token, or off
- a Go client for every call of the Dockhand API, usable without the tools
