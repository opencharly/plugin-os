# DESIGN.md — plugin-os: the kind `os`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the kind `os`, which this repository serves. Its rules have ids of their own, `D-OS-<n>`.

**D-OS-1 The kind `os` is an operating system, and what charly has to know to build and run something on
it.** Its fields: `family` (what a candy's `os_override:` entry for the name applies to every os of the
family), `package_manager`, and the two `init` nodes `container` and `system` that run services; `boot` is
the firmware a disk of it boots under (`uefi` unless written, `bios` or `uefi_secure`), and `version` the
release of the system.

**D-OS-2 `os` fixes the package manager, both inits and every conversion of a build.** A `source` names it
in `os:`, and every box and deployment that starts from that source uses it. A candy never names an init
system: its service strings and environment values have no `%`-specifiers, the init comes from the `os`, and
every service a stack declares is switched on.

**D-OS-3 An `os` may name other os words whose vocabulary it extends (`inherit`), add `inherit_package`, and
declare `format`: the rules a rendered service unit has to pass and the packages only this os can supply.**
`workaround` names a known defect of the os and what the build does about it; `bootstrap` is the command
that fills a root filesystem, what it installs and what it keeps between runs; `base_user`,
`bootstrapper`, `bootloader`, `disk_layout` and `installer` describe images and installers of the os.

**D-OS-4 The kind is part of the charly binary, the operating systems are not: a repository writes the ones
it uses, and the `init` nodes that they name.**

## Shapes

`schema/os.cue` holds `#Os` with its field definitions, `#OsInit`, `#Boot`, `#OsBootstrap`, `#OsFormat`,
`#OsBootstrapper`, `#OsDiskLayout` and `#OsInstaller`.
