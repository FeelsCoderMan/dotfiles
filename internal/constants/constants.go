// Package constants holds every name, path, URL, command, message and
// piece of help text the programs use, in one place.
//
// Paths without a leading / are relative to the repo, $HOME or the root
// folder, as their names say. Messages ending in Fmt are fmt format strings.
package constants

// ---------------------------------------------------------------------------
// Programs
// ---------------------------------------------------------------------------

// Names of the programs in this repo.
const (
	ProgramName        = "dotfiles"
	DisplayModeName    = "display-mode"
	SoftwareUpdateName = "software-update"
)

// Exit codes, following common CLI conventions.
const (
	ExitOK      = 0 // success
	ExitFailure = 1 // checks failed, install failed or the user said no
	ExitUsage   = 2 // wrong command, option or step name
)

// ---------------------------------------------------------------------------
// Steps
// ---------------------------------------------------------------------------

// Step names, as typed on the command line.
const (
	StepPackages  = "packages"
	StepShell     = "shell"
	StepDotfiles  = "dotfiles"
	StepSystem    = "system"
	StepPreflight = "preflight"
)

// StepInfo describes a step for --help.
type StepInfo struct {
	Name, Summary string
}

// Steps lists the selectable steps in the order they run, for --help.
var Steps = []StepInfo{
	{StepPackages, "dnf packages and Flatpaks listed in package-lists/"},
	{StepShell, "oh-my-zsh, zsh-autosuggestions, JetBrainsMono Nerd Font, zsh as login shell"},
	{StepDotfiles, "copies the configs into your home folder and builds display-mode and software-update"},
	{StepSystem, "points zsh at ~/.config/zsh; makes the login screen preselect niri (Plasma Login only)"},
}

// ---------------------------------------------------------------------------
// Downloads
// ---------------------------------------------------------------------------

const (
	FlathubRemote       = "flathub"
	FlathubRepoURL      = "https://dl.flathub.org/repo/flathub.flatpakrepo"
	FlathubAppAPI       = "https://flathub.org/api/v2/appstream/" // + app ID
	FlathubAppPage      = "https://flathub.org/apps/"             // + app ID
	OhMyZshRepo         = "https://github.com/ohmyzsh/ohmyzsh.git"
	AutosuggestionsRepo = "https://github.com/zsh-users/zsh-autosuggestions.git"
	NerdFontURL         = "https://github.com/ryanoasis/nerd-fonts/releases/latest/download/JetBrainsMono.zip"
)

// ---------------------------------------------------------------------------
// Paths
// ---------------------------------------------------------------------------

// Files in the repo.
const (
	DNFListPath     = "package-lists/dnf.txt"
	FlatpakListPath = "package-lists/flatpak.txt"
	RepoMarker      = DNFListPath // its presence identifies the repo folder
)

// GoSources are the repo paths whose changes mean display-mode and
// software-update must be rebuilt.
var GoSources = []string{"go.mod", "cmd", "internal"}

// Paths under $HOME.
const (
	OhMyZshPath         = ".oh-my-zsh"
	AutosuggestionsPath = ".oh-my-zsh/custom/plugins/zsh-autosuggestions"
	FontPath            = ".local/share/fonts/JetBrainsMono"
	ChezmoiConfigPath   = ".config/chezmoi/chezmoi.toml"
	ZshConfigPath       = ".config/zsh"                // ZDOTDIR: zsh reads .zshrc from here
	DisplayModePath     = ".local/bin/display-mode"    // niri's Super+P runs it
	SoftwareUpdatePath  = ".local/bin/software-update" // its systemd user timer runs it
)

// System paths. The /etc ones are relative to a root folder, so tests can
// use a temporary one.
const (
	RootDir             = "/"
	OSReleasePath       = "/etc/os-release"
	PlasmaLoginConfPath = "etc/plasmalogin.conf"
	ZshEnvPath          = "etc/zshenv" // read by every zsh before any file in $HOME
)

// Path pieces.
const (
	HomePrefix      = "~/"
	PathSeparator   = "/"
	Newline         = "\n"
	Space           = " "
	PasswdSeparator = ":"       // between the fields of a passwd entry
	ConfigDir       = ".config" // apps under it are shown as one folder each
	FontTempPattern = "nerd-font-*.zip"
)

// ---------------------------------------------------------------------------
// File formats
// ---------------------------------------------------------------------------

const (
	ListComment      = "#"         // starts a comment in package-lists/*.txt
	FedoraID         = "ID=fedora" // line in os-release on Fedora
	PreselectLine    = "PreselectedSession=niri.desktop"
	ZdotdirLine      = `export ZDOTDIR="$HOME/` + ZshConfigPath + `"`
	ChezmoiConfig    = "sourceDir = %q\n" // chezmoi.toml pointing at a repo
	ChezmoiDotPrefix = "dot_"             // chezmoi source names: dot_x is .x
	ChezmoiTemplate  = ".tmpl"
	HiddenPrefix     = "."

	SourceDirPattern  = `(?m)^\s*sourceDir\s*=\s*"(.*)"`
	AttrPrefixPattern = `^(executable_|private_|readonly_|empty_|symlink_)+`
	PreselectPattern  = `(?m)^PreselectedSession=`
	ZdotdirPattern    = `(?m)^\s*export\s+ZDOTDIR=`
)

// ---------------------------------------------------------------------------
// Commands and their arguments
// ---------------------------------------------------------------------------

// Programs that are run.
const (
	CmdSudo       = "sudo"
	CmdDNF        = "dnf"
	CmdRPM        = "rpm"
	CmdFlatpak    = "flatpak"
	CmdGit        = "git"
	CmdGetent     = "getent"
	CmdChsh       = "chsh"
	CmdGo         = "go"
	CmdZsh        = "zsh"
	CmdFcCache    = "fc-cache"
	CmdChezmoi    = "chezmoi"
	CmdSh         = "sh"
	CmdNiri       = "niri"
	CmdNoctalia   = "noctalia"
	CmdPkill      = "pkill"
	CmdNotifySend = "notify-send"
	CmdMirror     = "wl-mirror"
	CmdSettings   = "wdisplays"
	CmdPkcon      = "pkcon"
)

// RequiredCommands must exist before anything is installed.
var RequiredCommands = []string{CmdSudo, CmdDNF, CmdRPM, CmdGit, CmdGetent, CmdChsh, CmdGo}

// OptionalTools are used by .zshrc when present (name → path under $HOME).
var OptionalTools = map[string]string{
	"mise":     ".local/bin/mise",
	"bun":      ".bun",
	"opencode": ".opencode/bin",
}

// Arguments. Callers copy these slices before appending to them.
var (
	ArgsDNFNames     = []string{"repoquery", "--quiet", "--qf", `%{name}\n`}
	ArgsDNFRepos     = []string{"repoquery", "--quiet", "--available", "--latest-limit=1", "--qf", `%{name} %{repoid}\n`}
	ArgsDNFInstall   = []string{CmdDNF, "install", "-y"} // after sudo
	ArgsRPMInstalled = []string{"-q", "--quiet"}

	ArgsFlatpakInfo      = []string{"info", "--system"}
	ArgsFlatpakRemoteAdd = []string{CmdFlatpak, "remote-add", "--if-not-exists", FlathubRemote, FlathubRepoURL} // after sudo
	ArgsFlatpakInstall   = []string{CmdFlatpak, "install", "--system", "-y", FlathubRemote}                     // after sudo

	ArgsGitClone      = []string{"clone", "--depth", "1"}
	ArgsGetentPasswd  = []string{"passwd"}
	ArgsChshShell     = []string{"-s"}
	ArgsFcCache       = []string{"-f"}
	ArgsChezmoiStatus = []string{"status", "--source"}
	ArgsChezmoiApply  = []string{"apply", "--verbose", "--source"}
	ArgsGoBuild       = []string{"build", "-o"} // after go -C <repo>
	ArgsGoDir         = "-C"

	ArgsShScript = []string{CmdSh, "-c"} // after sudo
	// AppendPreselectScript appends PreselectLine ($1) under [Greeter] to
	// the file $2. "sh" fills $0.
	AppendPreselectScript = `printf '\n[Greeter]\n%s\n' "$1" >> "$2"`
	// AppendLineScript appends the line $1 to the file $2.
	AppendLineScript = `printf '%s\n' "$1" >> "$2"`

	ArgsNiriMsg     = []string{"msg"}
	ArgsNiriOutputs = []string{"msg", "-j", "outputs"}
	ArgsNiriOutput  = "output"
	ArgsNiriFocus   = []string{"action", "focus-monitor"}
	ArgsDmenu       = []string{"dmenu", "-p"}
	ArgsPkillExact  = []string{"-x"}
	ArgsNotifyApp   = []string{"-a"}
	ArgsOn          = "on"
	ArgsOff         = "off"

	ArgsNotifyIcon    = "-i"
	ArgsNotifyUrgency = "-u"

	ArgsPkconRefresh    = []string{"--plain", "--noninteractive", "refresh"}
	ArgsPkconGetUpdates = []string{"--plain", "get-updates"}
	ArgsPkconUpdate     = []string{"--plain", "--noninteractive", "update"}
	ArgsFlatpakUpdates  = []string{"remote-ls", "--updates", "--columns=application"}
	ArgsFlatpakUpdate   = []string{"update", "--noninteractive", "-y"}
	ArgsNeedsRestarting = []string{"needs-restarting", "-r"}
)

// PkillNoMatch is pkill's exit code when no process matched.
const PkillNoMatch = 1

// ---------------------------------------------------------------------------
// Plan
// ---------------------------------------------------------------------------

// Plan headings.
const (
	GroupDNF         = "dnf packages: installed system-wide (/usr)"
	GroupFlatpak     = "Flatpaks: installed system-wide (/var/lib/flatpak), from Flathub"
	GroupShell       = "Shell and font"
	GroupDotfilesFmt = "Configs: copied from this repo into %s (chezmoi asks before overwriting files you changed)"
	GroupSystem      = "System files under /etc (sudo)"
)

// Item IDs, so each step's Apply knows which planned item it's handling.
const (
	ItemDNF             = "dnf"
	ItemFlatpak         = "flatpak"
	ItemOhMyZsh         = "ohmyzsh"
	ItemAutosuggestions = "autosuggestions"
	ItemFont            = "font"
	ItemLoginShell      = "loginshell"
	ItemChezmoiConfig   = "config"
	ItemConfigFile      = "file"
	ItemPreselect       = "preselect"
	ItemZdotdir         = "zdotdir"
	ItemDisplayMode     = "displaymode"
	ItemSoftwareUpdate  = "softwareupdate"
)

// Item names and sources shown in the plan.
const (
	NameOhMyZsh          = "oh-my-zsh"
	NameAutosuggestions  = "zsh-autosuggestions"
	NameFont             = "JetBrainsMono Nerd Font"
	NameLoginShell       = "zsh as login shell"
	FromLoginShell       = "changes your login shell with chsh"
	NameChezmoiConfig    = "chezmoi settings"
	FromChezmoiConfigFmt = "points chezmoi at %s"
	NamePreselect        = "preselect niri"
	NameZdotdir          = "zsh reads ~/" + ZshConfigPath
	FromBuiltFmt         = "built from %s"
	FromReposFmt         = "from %s"
	FromAnyRepo          = "your enabled repos"
	RepoListSeparator    = ", "
)

// Plan output.
const (
	PlanSkippedLabel = "already in place, skipped: "
	PlanGroupFmt     = "\n%s\n"
	PlanItemFmt      = "  %s\n"
	PlanItemFromFmt  = "  %-*s %s\n"
	PlanItemToFmt    = "  %-*s → %s\n"
	PlanIndent       = "  "
	PlanWrapIndent   = "    "
	PlanListComma    = ","
	PlanStepFmt      = "\n==> %s\n"
	PlanWidth        = 96
	PlanNameWidth    = 26
)

// ---------------------------------------------------------------------------
// Check messages
// ---------------------------------------------------------------------------

const (
	MsgRoot              = "Run as your normal user, not root. sudo is used where needed."
	MsgNotFedoraFmt      = "This setup is for Fedora; %s doesn't say %s."
	MsgNoCommandFmt      = "Required command not found: %s"
	MsgReadListFmt       = "Can't read %s: %v"
	MsgDNFLookupFmt      = "Couldn't look up dnf packages: %v"
	MsgDNFMissingFmt     = "dnf package not found in enabled repos: %s (%s)"
	MsgFlathubFmt        = "Couldn't reach Flathub to check %s: %v"
	MsgFlatpakMissingFmt = "Flatpak not found on Flathub: %s (%s)"
	MsgFlathubStatusFmt  = "Flathub answered HTTP %d for %s"
	MsgUnreachableFmt    = "Can't reach %s: %v"
	MsgDownloadFmt       = "Can't download %s (HTTP %d)"
	MsgReadConfigsFmt    = "Can't read the configs in this repo: %v"
	MsgNoConfigsFmt      = "No configs (%s* files) found in %s"
	MsgOtherRepoFmt      = "%s uses sourceDir %s, not this repo (%s)."
	MsgOptionalToolFmt   = "%s not installed (~/%s): .zshrc skips it."
	MsgNoPlasmaLoginFmt  = "Plasma Login not installed: the '%s' step will skip the login-screen setting."
)

// Errors while planning or installing.
const (
	ErrRepoLookupFmt  = "looking up which repos provide the packages: %w"
	ErrUnknownItemFmt = "unknown item %q"
	ErrZipOutsideFmt  = "zip entry %q points outside %s"
	ErrWrapFmt        = "%s: %w" // "<what>: <error>"
	ErrPlanFmt        = "%s: plan: %w"
	ErrCommandFmt     = "%s %s: %w"
	ErrDownloadFmt    = "download %s: HTTP %d"
)

// ---------------------------------------------------------------------------
// dotfiles command line
// ---------------------------------------------------------------------------

// Commands.
const (
	CmdNameCheck   = "check"
	CmdNamePlan    = "plan"
	CmdNameInstall = "install"
	CmdNameHelp    = "help"

	SummaryCheck   = "Check everything, change nothing"
	SummaryPlan    = "Check, then show what would be installed and where"
	SummaryInstall = "Check, show the plan, ask, then install"
	SummaryHelp    = "Show help for a command"

	DetailsCheck = "Checks the system, the repo, every package name and every download link.\n" +
		"Lists all problems at once. Never changes anything."
	DetailsPlan = "Runs check, then lists everything the steps would install or change:\n" +
		"where each item comes from and where it goes. Never changes anything."
	DetailsInstall = "Runs check, shows the plan and asks for permission. Nothing is\n" +
		"installed until you answer y. Items already in place are skipped,\n" +
		"so running it again is safe."
)

// Options.
const (
	FlagYes       = "yes"
	FlagYesShort  = "y"
	FlagRepo      = "repo"
	FlagRepoShort = "r"
	FlagHelp      = "help"
	FlagHelpShort = "h"
	OptHelp       = "--help"
	OptHelpShort  = "-h"
	OptionPrefix  = "-"
	EndOfOptions  = "--"
)

// Answers that approve the plan.
var YesAnswers = []string{"y", "yes"}

// Progress and results.
const (
	OutChecking     = "==> Checking"
	OutWarningFmt   = "  ! %s\n"
	OutProblemsFmt  = "\n%d problem(s) found. Nothing was changed.\n"
	OutProblemFmt   = "  ✗ %s\n"
	OutChecksPassed = "  ✓ All checks passed."
	OutPlan         = "\n==> Plan"
	OutNothingToDo  = "\nEverything is already in place."
	OutFinished     = "\n==> Finished. Log out and back in to start niri with everything applied."
	OutConfirm      = "\nInstall the above? sudo will ask for your password. [y/N] "
)

// Errors shown by the dotfiles command line.
const (
	ErrChecksFailed   = "checks failed"
	ErrCancelled      = "cancelled, nothing was changed"
	ErrNoTerminal     = "can't ask for permission without a terminal; rerun with --yes to proceed"
	ErrReadAnswerFmt  = "reading your answer: %w"
	ErrNoRepo         = "can't find the dotfiles repo; run from its folder or pass --repo DIR"
	ErrNotRepoFmt     = "--repo %s: not a dotfiles repo (no %s)"
	ErrUnknownCmdFmt  = "unknown command %q"
	ErrUnknownOptFmt  = "unknown option %q"
	ErrUnknownStepFmt = "unknown step %q"
	ErrBadFlagFmt     = "%s: %s"
	FlagErrorPrefix   = "flag provided but not defined: " // Go's flag package says this
	ErrLineFmt        = "%s: %s\n"
	ErrUsageLineFmt   = "%s: %s\nRun '%s --help' for usage.\n"
)

// Help text.
const (
	HelpIntroFmt      = "%s sets up a Fedora machine with niri, Noctalia and these configs.\n\n"
	HelpUsageFmt      = "Usage:\n  %s <command> [options] [step...]\n\n"
	HelpCommands      = "Commands:"
	HelpEntryFmt      = "  %-10s %s\n"
	HelpOptions       = "\nOptions:"
	HelpMainHelpOpt   = "  -h, --help   Show help"
	HelpMoreFmt       = "\nRun '%s <command> --help' for a command's options.\n"
	HelpCmdUsageFmt   = "Usage: %s %s [options] [step...]\n\n%s\n\n"
	HelpYesOpt        = "  -y, --yes        Don't ask before installing"
	HelpRepoOpt       = "  -r, --repo DIR   Dotfiles repo folder (default: current folder,"
	HelpRepoOptMore   = "                   then the folder the executable is in)"
	HelpCmdHelpOpt    = "  -h, --help       Show this help"
	HelpExamplesFmt   = "\nExamples:\n  %s %s\n  %s %s %s %s\n"
	HelpExitStatusFmt = "\nExit status: %d success, %d failure or cancelled, %d usage error.\n"
	HelpSteps         = "Steps (run in this order; all of them when none are named):"
)

// ---------------------------------------------------------------------------
// display-mode
// ---------------------------------------------------------------------------

const (
	DisplayModePackage   = "./cmd/display-mode" // Go package, relative to the repo
	InternalScreenPrefix = "eDP"                // niri names the laptop's own screen eDP-1, eDP-2...
	NotifyAppName        = "Display"
	NotifyTitle          = "Display mode failed"
	MenuSeparator        = "\n"
)

// Menu prompts and choices.
const (
	PromptDisplayMode  = "Display mode"
	PromptSingleScreen = "Only one screen connected"
	ChoiceExtend       = "Extend"
	ChoiceMirror       = "Mirror"
	ChoiceLaptopOnly   = "Laptop screen only"
	ChoiceExternalOnly = "External screen only"
	ChoiceSettings     = "Display settings…"
)

// display-mode errors.
const (
	ErrListScreensFmt = "listing screens: %w"
	ErrReadScreensFmt = "reading niri's screen list: %w"
	ErrMenuFmt        = "showing the menu: %w"
	ErrNiriFmt        = "niri msg %s: %w"
	ErrArgumentFmt    = "%s: unexpected argument %q\n"
	ErrNotifyFmt      = "%s: couldn't show a notification either: %s\n"
)

// display-mode help.
const (
	DisplayHelpUsageFmt    = "Usage: %s\n\n"
	DisplayHelpIntro       = "Shows a menu of screen layouts and applies the one you pick:"
	DisplayHelpEntryFmt    = "  %-22s %s\n"
	DisplayHelpExtend      = "both screens on"
	DisplayHelpMirror      = "both screens on, the laptop screen shown on the external one"
	DisplayHelpLaptop      = "turns the external screen off"
	DisplayHelpExternal    = "turns the laptop screen off"
	DisplayHelpSettingsFmt = "opens %s"
	DisplayHelpOutro       = "\nniri runs it with Super+P. Errors also appear as a notification."
	DisplayHelpOpt         = "  -h, --help   Show this help"
)

// ---------------------------------------------------------------------------
// software-update
// ---------------------------------------------------------------------------

const (
	SoftwareUpdatePackage = "./cmd/software-update" // Go package, relative to the repo
	UpdateAppName         = "Software Update"
	UpdateIcon            = "system-software-update"
	UrgencyLow            = "low"
	UrgencyNormal         = "normal"
	UrgencyCritical       = "critical"

	// PkconNothingToDo is pkcon's exit code when there was nothing to do,
	// such as an update with no updates.
	PkconNothingToDo = 5
	// NeedsRestartExit is dnf needs-restarting -r's exit code when the
	// computer should be restarted.
	NeedsRestartExit = 1

	PkgIDOpen  = "(" // pkcon get-updates ends each package line with (repo)
	PkgIDClose = ")"
	PkgFields  = 3 // type, package, (repo)
)

// software-update notifications.
const (
	UpdateTitleInstalling = "Installing software updates"
	UpdateTitleDone       = "Software updates installed"
	UpdateTitleFailed     = "Software update failed"
	UpdateBodyCountFmt    = "%s and %s"
	UpdatePackagesFmt     = "%d system package(s)"
	UpdateAppsFmt         = "%d Flatpak app(s)"
	UpdateBodyDoneFmt     = "%s updated."
	UpdateBodyRestart     = " Restart the computer to finish."
	UpdateBodyFailedFmt   = "%v\nDetails: journalctl --user -u " + SoftwareUpdateName
)

// software-update errors.
const (
	ErrRefreshFmt      = "refreshing the package lists: %w"
	ErrListUpdatesFmt  = "listing package updates: %w"
	ErrListFlatpaksFmt = "listing Flatpak updates: %w"
	ErrUpdateFmt       = "installing package updates: %w"
	ErrFlatpakFmt      = "updating Flatpaks: %w"
	ErrUpdateNotifyFmt = "%s: couldn't show a notification: %v\n"
)

// software-update help.
const (
	UpdateHelpUsageFmt = "Usage: %s\n\n"
	UpdateHelpIntro    = "Installs every system package and Flatpak update, then shows a notification\n" +
		"saying what was updated and whether to restart. Nothing is shown when\n" +
		"everything is up to date; errors also appear as a notification.\n\n" +
		"A systemd user timer runs it 10 minutes after login and every 12 hours,\n" +
		"only on AC power. Run it now with: systemctl --user start " + SoftwareUpdateName
	UpdateHelpOpt = "  -h, --help   Show this help"
)
