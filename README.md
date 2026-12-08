# dotfiles

A Fedora desktop environment configured with [niri](https://github.com/YaLTeR/niri), a
scrollable tiling window manager that arranges windows side by side, and
[Noctalia](https://noctalia.dev), which provides a top bar, application launcher,
notifications, and lock screen.

## Requirements

- Fedora 44 (kernel 7.3.7)
- git 2.56.1
- Go 1.27.3

## Quick Start

```sh
cd ~/dotfiles
go build -o dotfiles ./cmd/cli
./dotfiles install
```

Log out and choose niri desktop session on login screen when it finishes.

Configuration files are maintained in `dot_config/` and applied with
[chezmoi](https://www.chezmoi.io/). Package selections are documented in
`package-lists/dnf.txt` and `package-lists/flatpak.txt`.

To update, `chezmoi update` pulls the repo and applies config changes. If the package
lists or the Go code changed, also rebuild and install; items already in place are skipped:

```sh
chezmoi update
go build -o dotfiles ./cmd/cli
./dotfiles install
```

How `./dotfiles` works, its commands and steps: [docs/cli.md](docs/cli.md).

## License

[GPL-2.0](LICENSE)
