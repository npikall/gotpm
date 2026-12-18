// Package compiler implements the compiler command: it moves the project's
// compiler pin, and installs, shows and deletes the compilers in the compiler
// directory.
package compiler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"charm.land/log/v2"
	"github.com/npikall/gotpm/internal/cmds/run"
	"github.com/npikall/gotpm/internal/compilers"
	"github.com/npikall/gotpm/internal/deps"
	"github.com/npikall/gotpm/internal/manifest"
	"github.com/npikall/gotpm/internal/ui"
)

// Pin writes version as the compiler pin of the project the working directory
// belongs to, or the latest stable release when version is "", and reports
// the move on out. A pre-release is pinned only when named. A version below
// the project's floor, the highest compiler requirement of the project and
// its installed declared dependencies, is refused. The pinned compiler is
// installed when missing, before the manifest is written, so a version with
// no release leaves the manifest as it was.
func Pin(ctx context.Context, version string, out io.Writer, logger *log.Logger) error {
	project, err := deps.OpenProject()
	if err != nil {
		return err
	}
	dir, err := compilers.OpenDir()
	if err != nil {
		return err
	}
	floor, err := run.ProjectFloor(project, out, logger)
	if err != nil {
		return err
	}
	if version == "" {
		if version, err = latest(ctx); err != nil {
			return err
		}
	}
	if err := compilers.CheckPin(version, floor); err != nil {
		return err
	}
	if err := run.Ensure(ctx, dir, version, out, logger); err != nil {
		return err
	}
	return movePin(project, version, out)
}

// movePin writes version as the project's compiler pin and reports the move
// from the previous one, if any, on out.
func movePin(project *deps.Project, version string, out io.Writer) error {
	previous := project.CompilerPin()
	if previous == version {
		ui.Finfof(out, "compiler %s is already pinned in %s", ui.Version(version), project.File)
		return nil
	}
	if err := project.SetCompilerPin(version); err != nil {
		return err
	}
	if previous == "" {
		ui.Finfof(out, "pinned compiler %s in %s", ui.Version(version), project.File)
	} else {
		ui.Finfof(out, "moved the compiler pin from %s to %s in %s", ui.Version(previous), ui.Version(version), project.File)
	}
	return nil
}

// Install installs version into the compiler directory, or the latest stable
// release when version is "". It reads no project and pins nothing.
func Install(ctx context.Context, version string, out io.Writer, logger *log.Logger) error {
	dir, err := compilers.OpenDir()
	if err != nil {
		return err
	}
	if version == "" {
		if version, err = latest(ctx); err != nil {
			return err
		}
	}
	if _, err := dir.Binary(version); err == nil {
		ui.Finfof(out, "compiler %s is already installed", ui.Version(version))
		return nil
	}
	if err := run.Ensure(ctx, dir, version, out, logger); err != nil {
		return err
	}
	ui.Finfof(out, "installed compiler %s", ui.Version(version))
	return nil
}

// latest is the version of the latest stable release.
func latest(ctx context.Context) (string, error) {
	release, err := ui.WithSpinner(" looking up the latest compiler release", func() (compilers.Release, error) {
		return compilers.Latest(ctx, compilers.Default())
	})
	return release.Version, err
}

// List prints the installed compilers to out in version order, marking the
// newest stable one and, inside a project, its compiler pin, installed or not.
func List(out io.Writer, logger *log.Logger) error {
	dir, err := compilers.OpenDir()
	if err != nil {
		return err
	}
	logger.Debug("looking in", "directory", dir.Root)
	installed, err := dir.Installed()
	if err != nil {
		return err
	}
	pinned, err := projectPin()
	if err != nil {
		return err
	}
	if len(installed) == 0 {
		ui.Finfof(out, "no compiler installed")
	}
	newest := compilers.NewestStable(installed)
	for _, version := range withPin(installed, pinned) {
		_, _ = fmt.Fprintln(out, ui.Item(0, version+marks(version, newest, pinned, slices.Contains(installed, version))))
	}
	if len(installed) > 0 {
		footer := fmt.Sprintf("Total: %d compilers installed", len(installed))
		_, _ = fmt.Fprintf(out, "\n%s\n", ui.Muted.Render(footer))
	}
	return nil
}

// Uninstall deletes a compiler from the compiler directory, pinned by some
// project or not.
func Uninstall(version string, out io.Writer, logger *log.Logger) error {
	dir, err := compilers.OpenDir()
	if err != nil {
		return err
	}
	logger.Debug("uninstalling compiler", "version", version, "path", dir.Path(version))
	if err := dir.Uninstall(version); err != nil {
		return err
	}
	ui.Finfof(out, "uninstalled compiler %s", ui.Version(version))
	return nil
}

// projectPin is the compiler pin of the project the working directory belongs
// to, "" when it pins none or there is no project.
func projectPin() (string, error) {
	project, err := deps.OpenProject()
	if errors.Is(err, manifest.ErrManifestNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return project.CompilerPin(), nil
}

// withPin is installed with pinned added in its place, when it is missing.
func withPin(installed []string, pinned string) []string {
	if pinned == "" || slices.Contains(installed, pinned) {
		return installed
	}
	versions := append(slices.Clone(installed), pinned)
	slices.SortFunc(versions, compilers.CompareVersions)
	return versions
}

// marks says what is special about version: the newest stable compiler, the
// project's compiler pin, and whether a pin is installed.
func marks(version, newest, pinned string, installed bool) string {
	var notes []string
	if version == newest {
		notes = append(notes, ui.Green.Render("newest"))
	}
	if version == pinned {
		notes = append(notes, ui.AccentBold.Render("pinned"))
	}
	if !installed {
		notes = append(notes, ui.YellowBold.Render("not installed"))
	}
	if len(notes) == 0 {
		return ""
	}
	return "  " + ui.Muted.Render("(") + strings.Join(notes, ui.Muted.Render(", ")) + ui.Muted.Render(")")
}
