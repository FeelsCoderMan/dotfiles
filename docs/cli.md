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
| `dotfiles` | copies the configs into your home folder (asks before overwriting your changes) and builds `display-mode` (Super+P) and `software-update` (automatic updates, see below) into `~/.local/bin` |
| `system` | points zsh at `~/.config/zsh` (in `/etc/zshenv`), makes the login screen preselect niri (Plasma Login only) |

## Automatic updates

`software-update` stands in for Plasma's unattended updates. The
`software-update.timer` systemd user timer runs it 10 minutes after login and
every 12 hours, but only on AC power. It installs every system package update
through PackageKit and every Flatpak update, without asking for a password. It
then shows a notification saying what was updated and whether to restart. When
everything is already up to date it shows nothing.

```sh
systemctl --user start software-update      # update now
systemctl --user list-timers software-update
journalctl --user -u software-update        # what the last run did
systemctl --user disable --now software-update.timer  # turn it off
```
