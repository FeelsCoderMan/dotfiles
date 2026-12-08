package steps

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"dotfiles/internal/constants"
	"dotfiles/internal/system"
	"dotfiles/internal/system/systemtest"
)

const (
	goodApp  = "org.good.App"
	bogusApp = "org.bogus.App"
)

// packageLists is a repo with three dnf packages and two Flatpaks.
var packageLists = map[string]string{
	constants.DNFListPath:     "zsh\nniri\nwl-mirror\n",
	constants.FlatpakListPath: goodApp + "\n" + bogusApp + "\n",
}

func repoquery(pkgs ...string) string {
	return cmdline(constants.CmdDNF, system.Args(constants.ArgsDNFNames, pkgs...)...)
}

func rpmQuery(pkg string) string {
	return cmdline(constants.CmdRPM, system.Args(constants.ArgsRPMInstalled, pkg)...)
}

func flatpakInfo(app string) string {
	return cmdline(constants.CmdFlatpak, system.Args(constants.ArgsFlatpakInfo, app)...)
}

func TestPackagesCheck(t *testing.T) {
	allPackages := repoquery("zsh", "niri", "wl-mirror")

	tests := map[string]struct {
		outputs  map[string]string
		statuses map[string]int
		wantErrs []string
	}{
		"everything is available": {
			outputs: map[string]string{allPackages: "zsh\nniri\nwl-mirror\n"},
			statuses: map[string]int{
				constants.FlathubAppAPI + goodApp:  http.StatusOK,
				constants.FlathubAppAPI + bogusApp: http.StatusOK,
				constants.FlathubRepoURL:           http.StatusOK,
			},
		},
		"a package no repo provides": {
			outputs: map[string]string{allPackages: "zsh\nniri\n"},
			statuses: map[string]int{
				constants.FlathubAppAPI + goodApp:  http.StatusOK,
				constants.FlathubAppAPI + bogusApp: http.StatusOK,
				constants.FlathubRepoURL:           http.StatusOK,
			},
			wantErrs: []string{fmt.Sprintf(constants.MsgDNFMissingFmt, "wl-mirror", constants.DNFListPath)},
		},
		"an app missing from Flathub": {
			outputs: map[string]string{allPackages: "zsh\nniri\nwl-mirror\n"},
			statuses: map[string]int{
				constants.FlathubAppAPI + goodApp:  http.StatusOK,
				constants.FlathubAppAPI + bogusApp: http.StatusNotFound,
				constants.FlathubRepoURL:           http.StatusOK,
			},
			wantErrs: []string{fmt.Sprintf(constants.MsgFlatpakMissingFmt, bogusApp, constants.FlatpakListPath)},
		},
		"Flathub answers with an error": {
			outputs: map[string]string{allPackages: "zsh\nniri\nwl-mirror\n"},
			statuses: map[string]int{
				constants.FlathubAppAPI + goodApp:  http.StatusOK,
				constants.FlathubAppAPI + bogusApp: http.StatusInternalServerError,
				constants.FlathubRepoURL:           http.StatusOK,
			},
			wantErrs: []string{fmt.Sprintf(constants.MsgFlathubStatusFmt, http.StatusInternalServerError, bogusApp)},
		},
		"every problem at once": {
			statuses: map[string]int{
				constants.FlathubAppAPI + goodApp: http.StatusOK,
			},
			wantErrs: []string{
				fmt.Sprintf(constants.MsgDNFLookupFmt, systemtest.ExitError{Line: allPackages}),
				fmt.Sprintf(constants.MsgFlathubFmt, bogusApp, systemtest.ErrUnreachable),
				fmt.Sprintf(constants.MsgUnreachableFmt, constants.FlathubRepoURL, systemtest.ErrUnreachable),
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			sys := &systemtest.Fake{Outputs: tc.outputs, Statuses: tc.statuses}
			errs, _ := messages(Packages{newEnv(t, sys, packageLists)}.Check(ctx))

			if !slices.Equal(errs, tc.wantErrs) {
				t.Errorf("errors: expected: %#v, got: %#v", tc.wantErrs, errs)
			}
		})
	}
}

func TestPackagesPlanAndApply(t *testing.T) {
	remoteAdd := cmdline(constants.CmdSudo, constants.ArgsFlatpakRemoteAdd...)

	tests := map[string]struct {
		outputs     map[string]string
		flatpak     bool // flatpak is installed
		wantPending []string
		wantFrom    []string
		wantRan     []string
	}{
		"installs only what's missing": {
			outputs: map[string]string{
				rpmQuery("zsh"):  "",
				rpmQuery("niri"): "",
				cmdline(constants.CmdDNF, system.Args(constants.ArgsDNFRepos, "wl-mirror")...): "wl-mirror fedora\n",
				flatpakInfo(goodApp): "installed",
			},
			flatpak:     true,
			wantPending: []string{"wl-mirror", bogusApp},
			wantFrom:    []string{fmt.Sprintf(constants.FromReposFmt, "fedora"), constants.FlathubAppPage + bogusApp},
			wantRan: []string{
				cmdline(constants.CmdSudo, system.Args(constants.ArgsDNFInstall, "wl-mirror")...),
				remoteAdd,
				cmdline(constants.CmdSudo, system.Args(constants.ArgsFlatpakInstall, bogusApp)...),
			},
		},
		"a package from several repos lists them all": {
			outputs: map[string]string{
				rpmQuery("zsh"):  "",
				rpmQuery("niri"): "",
				cmdline(constants.CmdDNF, system.Args(constants.ArgsDNFRepos, "wl-mirror")...): "wl-mirror updates\nwl-mirror fedora\n",
				flatpakInfo(goodApp):  "installed",
				flatpakInfo(bogusApp): "installed",
			},
			flatpak:     true,
			wantPending: []string{"wl-mirror"},
			wantFrom:    []string{fmt.Sprintf(constants.FromReposFmt, "fedora"+constants.RepoListSeparator+"updates")},
			wantRan:     []string{cmdline(constants.CmdSudo, system.Args(constants.ArgsDNFInstall, "wl-mirror")...)},
		},
		"everything installed runs nothing": {
			outputs: map[string]string{
				rpmQuery("zsh"):       "",
				rpmQuery("niri"):      "",
				rpmQuery("wl-mirror"): "",
				flatpakInfo(goodApp):  "installed",
				flatpakInfo(bogusApp): "installed",
			},
			flatpak: true,
		},
		"without flatpak every app is pending": {
			outputs: map[string]string{
				rpmQuery("zsh"):       "",
				rpmQuery("niri"):      "",
				rpmQuery("wl-mirror"): "",
			},
			wantPending: []string{goodApp, bogusApp},
			wantFrom:    []string{constants.FlathubAppPage + goodApp, constants.FlathubAppPage + bogusApp},
			wantRan: []string{
				remoteAdd,
				cmdline(constants.CmdSudo, system.Args(constants.ArgsFlatpakInstall, goodApp, bogusApp)...),
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			sys := &systemtest.Fake{Outputs: tc.outputs}

			if tc.flatpak {
				sys.Paths = map[string]string{constants.CmdFlatpak: "/usr/bin/flatpak"}
			}

			p := Packages{newEnv(t, sys, packageLists)}
			pending := pendingOf(mustPlan(t, p))

			if got := names(pending); !slices.Equal(got, tc.wantPending) {
				t.Fatalf("pending: expected: %#v, got: %#v", tc.wantPending, got)
			}

			var from []string

			for _, it := range pending {
				from = append(from, it.From)
			}

			if !slices.Equal(from, tc.wantFrom) {
				t.Errorf("sources: expected: %#v, got: %#v", tc.wantFrom, from)
			}

			if err := p.Apply(ctx, pending); err != nil {
				t.Fatal(err)
			}

			if !slices.Equal(sys.Ran, tc.wantRan) {
				t.Errorf("commands: expected: %#v, got: %#v", tc.wantRan, sys.Ran)
			}
		})
	}
}
