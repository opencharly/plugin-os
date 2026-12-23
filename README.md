# plugin-os

The kind `os`: an operating system, and what charly has to know to build and run something on it.

## What it provides

- `kind:os` — one node for one operating system: its family, its package manager, the inits that run services,
  and how a disk of it boots. A `source` names it in `os:`, and every box and deployment that starts from that
  source uses it.

## Use it

The kind is part of the charly binary, the operating systems are not: a repository writes the ones it uses, and
the `init` nodes they name. This `charly.yml` is complete:

```yaml
repo: example/demo                  # the GitHub owner and name of your repository

arch:                               # the operating system
  os:
    description: Arch Linux.
    family: arch
    package_manager: pacman
    init: {container: supervisord, system: systemd}   # the next two nodes
supervisord: {init: {description: Runs services in a container., format: supervisord}}
systemd: {init: {description: Runs services on a booted system., format: systemd}}

arch-image:                         # an image that holds it, of the kind `source`
  source:
    description: The Arch Linux base image.
    oci: quay.io/archlinux/archlinux:latest
    os: arch

my-box:                             # a box is the one node without a kind word
  description: A box that installs its packages with pacman.
  from: arch-image
```

Run `charly box validate` in the directory of that `charly.yml`. It checks every node of the file, not only the
boxes. It ends with exit code 0, or names the file, the line and the mistake.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-os/plugin-os/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
