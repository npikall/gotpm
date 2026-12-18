package ui_test

import (
	"errors"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/npikall/gotpm/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// errBoom stands in for whatever the wrapped work failed with.
var errBoom = errors.New("boom")

func TestPackage(t *testing.T) {
	t.Parallel()
	for _, ref := range []string{"@preview/my-pkg:0.1.0", "@local/foo:1.2.3", "@preview/bar:*.*.*"} {
		assert.Contains(t, ui.Package(ref), ref, "Package(%q) must contain the reference", ref)
	}
}

func TestVersionHighlightsTheVersion(t *testing.T) {
	t.Parallel()
	got := ui.Version("0.13.1")

	assert.Equal(t, "0.13.1", ansi.Strip(got))
	assert.NotEqual(t, ansi.Strip(got), got, "Version must style its output")
}

func TestItemIsBulletedOnATerminal(t *testing.T) { //nolint: paralleltest
	ui.UseTerminalStdout(t, true)

	assert.Equal(t, "  • @local", ansi.Strip(ui.Item(0, "@local")))
	assert.Equal(t, "  • cetz", ansi.Strip(ui.Item(1, "cetz")), "a heading's entries sit right under it")
}

func TestItemIsPlainWhenPiped(t *testing.T) { //nolint: paralleltest
	ui.UseTerminalStdout(t, false)

	assert.Equal(t, "@local", ui.Item(0, "@local"))
	assert.Equal(t, "  cetz", ui.Item(1, "cetz"), "nesting stays readable")
}

func TestCommandStylesAShellPrompt(t *testing.T) {
	t.Parallel()
	got := ui.Command("rm -f thumbnail.png")

	assert.Equal(t, "$ rm -f thumbnail.png", ansi.Strip(got))
	assert.NotEqual(t, ansi.Strip(got), got, "Command must style its output")
}

func TestWithSpinner_PassesTheResultThrough(t *testing.T) {
	t.Parallel()
	value, err := ui.WithSpinner("working", func() (string, error) { return "done", nil })

	require.NoError(t, err)
	assert.Equal(t, "done", value)
}

func TestWithSpinner_PassesTheErrorThrough(t *testing.T) {
	t.Parallel()
	value, err := ui.WithSpinner("working", func() (string, error) { return "half", errBoom })

	require.ErrorIs(t, err, errBoom)
	assert.Equal(t, "half", value, "a failing call keeps whatever it returned alongside the error")
}

func TestSpin_PassesTheErrorThrough(t *testing.T) {
	t.Parallel()
	require.NoError(t, ui.Spin("working", func() error { return nil }))
	require.ErrorIs(t, ui.Spin("working", func() error { return errBoom }), errBoom)
}

func TestNotesPrintsWhatIsThere(t *testing.T) {
	t.Parallel()
	ui.Notes("", "")
	ui.Notes("replaced", "")
	ui.Notes("", "drifted")
}

func TestStdoutAndStderrReturnWriters(t *testing.T) {
	t.Parallel()
	assert.NotNil(t, ui.Stdout())
	assert.NotNil(t, ui.Stderr())
	_, err := ui.Stderr().Write(nil)
	require.NoError(t, err)
}

func TestPrintersWriteWithoutPanicking(t *testing.T) {
	t.Parallel()
	ui.Print("plain")
	ui.Printf("%s\n", "formatted")
	ui.Missingf("%s", "thing")
	ui.Error(errBoom)
}
