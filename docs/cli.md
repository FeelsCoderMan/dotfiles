# The dotfiles command

`install` checks everything first: packages, download links and paths. If anything is
wrong, it lists every problem and changes nothing. Then it shows everything it will
install, where each item comes from and where it goes, and asks before changing anything.

| Command | What it does |
|---|---|
| `./dotfiles check` | Only check, change nothing |
| `./dotfiles plan` | Check, then show the plan |
| `./dotfiles install` | Check, show the plan, ask, install |
| `./dotfiles --help` | All commands, steps and options |

To run only some steps, name them: `./dotfiles install shell dotfiles`.

| Step | What it does |
|---|---|
| `packages` | dnf packages from `package-lists/dnf.txt`, Flatpaks from `package-lists/flatpak.txt` |
| `shell` | oh-my-zsh, zsh-autosuggestions, JetBrainsMono Nerd Font, zsh as login shell |
| `dotfiles` | copies the configs into your home folder (asks before overwriting your changes) and builds `display-mode` (Super+P) into `~/.local/bin` |
| `system` | points zsh at `~/.config/zsh` (in `/etc/zshenv`), makes the login screen preselect niri (Plasma Login only) |
