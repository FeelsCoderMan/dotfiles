package steps

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"sort"
	"strings"

	"dotfiles/internal/constants"
	"dotfiles/internal/installer"
	"dotfiles/internal/system"
)

// Packages installs the dnf packages and Flatpaks listed in the repo's
// package lists.
type Packages struct {
	Env
}

func (p Packages) Name() string {
	return constants.StepPackages
}

func (p Packages) dnfList() string {
	return filepath.Join(p.Repo, constants.DNFListPath)
}

func (p Packages) flatpakList() string {
	return filepath.Join(p.Repo, constants.FlatpakListPath)
}

func (p Packages) Check(ctx context.Context) []installer.Problem {
	var ps []installer.Problem

	pkgs, err := readList(p.dnfList())
	if err != nil {
		ps = append(ps, installer.Errorf(constants.MsgReadListFmt, constants.DNFListPath, err))
	} else if len(pkgs) > 0 {
		ps = append(ps, p.checkDNF(ctx, pkgs)...)
	}

	apps, err := readList(p.flatpakList())
	if err != nil {
		ps = append(ps, installer.Errorf(constants.MsgReadListFmt, constants.FlatpakListPath, err))
	}

	for _, app := range apps {
		code, err := p.Sys.Status(ctx, constants.FlathubAppAPI+app)

		switch {
		case err != nil:
			ps = append(ps, installer.Errorf(constants.MsgFlathubFmt, app, err))
		case code == http.StatusNotFound:
			ps = append(ps, installer.Errorf(constants.MsgFlatpakMissingFmt, app, constants.FlatpakListPath))
		case code != http.StatusOK:
			ps = append(ps, installer.Errorf(constants.MsgFlathubStatusFmt, code, app))
		}
	}

	return append(ps, checkURLs(ctx, p.Sys, constants.FlathubRepoURL)...)
}

// checkDNF reports every package that no enabled repo provides.
func (p Packages) checkDNF(ctx context.Context, pkgs []string) []installer.Problem {
	out, err := p.Sys.Output(ctx, constants.CmdDNF, system.Args(constants.ArgsDNFNames, pkgs...)...)
	if err != nil {
		return []installer.Problem{installer.Errorf(constants.MsgDNFLookupFmt, err)}
	}

	found := map[string]bool{}

	for _, n := range strings.Fields(out) {
		found[n] = true
	}

	var ps []installer.Problem

	for _, n := range pkgs {
		if !found[n] {
			ps = append(ps, installer.Errorf(constants.MsgDNFMissingFmt, n, constants.DNFListPath))
		}
	}

	return ps
}

func (p Packages) Plan(ctx context.Context) ([]installer.Item, error) {
	pkgs, err := readList(p.dnfList())
	if err != nil {
		return nil, err
	}

	apps, err := readList(p.flatpakList())
	if err != nil {
		return nil, err
	}

	var items, missing []installer.Item

	for _, n := range pkgs {
		_, err := p.Sys.Output(ctx, constants.CmdRPM, system.Args(constants.ArgsRPMInstalled, n)...)
		it := installer.Item{ID: constants.ItemDNF, Group: constants.GroupDNF, Name: n, Done: err == nil}

		if it.Done {
			items = append(items, it)
		} else {
			missing = append(missing, it)
		}
	}

	if len(missing) > 0 {
		repos, err := p.repos(ctx, missing)
		if err != nil {
			return nil, err
		}

		for i := range missing {
			missing[i].From = fmt.Sprintf(constants.FromReposFmt, repos[missing[i].Name])
		}
	}

	items = append(missing, items...)

	_, flatpakErr := p.Sys.LookPath(constants.CmdFlatpak)

	for _, app := range apps {
		done := false

		if flatpakErr == nil {
			_, err := p.Sys.Output(ctx, constants.CmdFlatpak, system.Args(constants.ArgsFlatpakInfo, app)...)
			done = err == nil
		}

		items = append(items, installer.Item{
			ID:    constants.ItemFlatpak,
			Group: constants.GroupFlatpak,
			Name:  app,
			From:  constants.FlathubAppPage + app,
			Done:  done,
		})
	}

	return items, nil
}

// repos maps each package name to the repos that provide it.
func (p Packages) repos(ctx context.Context, items []installer.Item) (map[string]string, error) {
	args := system.Args(constants.ArgsDNFRepos)

	for _, it := range items {
		args = append(args, it.Name)
	}

	out, err := p.Sys.Output(ctx, constants.CmdDNF, args...)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrRepoLookupFmt, err)
	}

	found := map[string][]string{}

	for _, l := range strings.Split(out, constants.Newline) {
		if f := strings.Fields(l); len(f) == 2 {
			found[f[0]] = append(found[f[0]], f[1])
		}
	}

	res := map[string]string{}

	for _, it := range items {
		r := found[it.Name]
		sort.Strings(r)
		res[it.Name] = strings.Join(r, constants.RepoListSeparator)

		if res[it.Name] == "" {
			res[it.Name] = constants.FromAnyRepo
		}
	}

	return res, nil
}

func (p Packages) Apply(ctx context.Context, pending []installer.Item) error {
	var pkgs, apps []string

	for _, it := range pending {
		switch it.ID {
		case constants.ItemDNF:
			pkgs = append(pkgs, it.Name)
		case constants.ItemFlatpak:
			apps = append(apps, it.Name)
		}
	}

	if len(pkgs) > 0 {
		if err := p.Sys.Run(ctx, constants.CmdSudo, system.Args(constants.ArgsDNFInstall, pkgs...)...); err != nil {
			return err
		}
	}

	if len(apps) > 0 {
		if err := p.Sys.Run(ctx, constants.CmdSudo, system.Args(constants.ArgsFlatpakRemoteAdd)...); err != nil {
			return err
		}

		return p.Sys.Run(ctx, constants.CmdSudo, system.Args(constants.ArgsFlatpakInstall, apps...)...)
	}

	return nil
}
