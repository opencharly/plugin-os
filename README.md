# plugin-os

The kind `os`: an operating system, and what a build has to know of it.

## What it provides

- `kind:os` — the package manager, the init that runs services in a container and the one that runs them on
  a booted system, the firmware, and how a disk or an installer of this system is made.

A source names its `os`, and with it every box and deployment that starts from the source knows how packages
are installed and how services run.

## Use it

The kind is built into charly, so a repository's `charly.yml` names it directly:

```yaml
arch:
  os:
    description: Arch Linux.
    family: arch
    package_manager: pacman
    init: {container: supervisord, system: systemd}   # two `init` nodes

arch-image:
  source:
    description: The Arch Linux base image.
    oci: quay.io/archlinux/archlinux
    os: arch
```

`charly box validate`, run in the repository's root, checks it.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-os/plugin-os/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
