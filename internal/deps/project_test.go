package deps_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/npikall/gotpm/internal/deps"
	"github.com/npikall/gotpm/internal/lockfile"
	"github.com/npikall/gotpm/internal/manifest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const projectManifest = "[package]\nname = \"doc\"\nversion = \"0.1.0\"\nentrypoint = \"main.typ\"\n"

func TestOpenProjectAt_FindsTheManifestInAParent(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	file := filepath.Join(root, manifest.FileName)
	require.NoError(t, os.WriteFile(file, []byte(projectManifest), 0o600))
	sub := filepath.Join(root, "chapters")
	require.NoError(t, os.Mkdir(sub, 0o750))

	project, err := deps.OpenProjectAt(sub)

	require.NoError(t, err)
	assert.Equal(t, root, project.Dir)
	assert.Equal(t, file, project.File)
	assert.Equal(t, "doc", project.Manifest.Package.Name)
}

func TestOpenProjectAt_SuggestsInitWithoutAManifest(t *testing.T) {
	t.Parallel()

	_, err := deps.OpenProjectAt(t.TempDir())

	require.ErrorIs(t, err, manifest.ErrManifestNotFound)
	assert.Contains(t, err.Error(), "gotpm init")
}

func TestOpenProjectAt_ReportsAnUnreadableManifest(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, manifest.FileName), []byte("not = [toml"), 0o600))

	_, err := deps.OpenProjectAt(root)

	require.Error(t, err)
	assert.NotContains(t, err.Error(), "gotpm init")
}

func TestOpenProjectReadsTheWorkingDirectory(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, manifest.FileName), []byte(projectManifest), 0o600))
	t.Chdir(root)

	project, err := deps.OpenProject()

	require.NoError(t, err)
	assert.Equal(t, "doc", project.Manifest.Package.Name)
}

func TestProjectSetDependenciesUpdatesFileAndMemory(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, manifest.FileName), []byte(projectManifest), 0o600))
	project, err := deps.OpenProjectAt(root)
	require.NoError(t, err)
	want := []string{"github.com/a/cetz"}

	require.NoError(t, project.SetDependencies(want))

	assert.Equal(t, want, project.Dependencies())
	reopened, err := deps.OpenProjectAt(root)
	require.NoError(t, err)
	assert.Equal(t, want, reopened.Dependencies())
}

func TestProjectSetDependenciesReportsAMissingFile(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, manifest.FileName), []byte(projectManifest), 0o600))
	project, err := deps.OpenProjectAt(root)
	require.NoError(t, err)
	require.NoError(t, os.Remove(project.File))

	require.Error(t, project.SetDependencies([]string{"github.com/a/cetz"}))
}

func TestSetFonts_WritesTheManifestAndTheLoadedCopy(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, manifest.FileName), []byte(projectManifest), 0o600))
	project, err := deps.OpenProjectAt(root)
	require.NoError(t, err)

	require.NoError(t, project.SetFonts([]string{"Lato"}))

	assert.Equal(t, []string{"Lato"}, project.Fonts())
	reopened, err := deps.OpenProjectAt(root)
	require.NoError(t, err)
	assert.Equal(t, []string{"Lato"}, reopened.Fonts())
}

func TestSetFonts_ReportsAMissingManifest(t *testing.T) {
	t.Parallel()
	project := &deps.Project{File: filepath.Join(t.TempDir(), manifest.FileName), Manifest: &manifest.Manifest{}}

	require.Error(t, project.SetFonts([]string{"Lato"}))
	assert.Empty(t, project.Fonts())
}

func openProject(t *testing.T) *deps.Project {
	t.Helper()
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, manifest.FileName), []byte(projectManifest), 0o600))
	project, err := deps.OpenProjectAt(root)
	require.NoError(t, err)
	return project
}

func TestCompilerRequirement(t *testing.T) {
	t.Parallel()
	project := openProject(t)
	assert.Empty(t, project.CompilerRequirement())

	project.Manifest.Package.Compiler = "0.13.0"

	assert.Equal(t, "0.13.0", project.CompilerRequirement())
}

func TestSetCompilerPin_WritesTheManifestAndTheLoadedCopy(t *testing.T) {
	t.Parallel()
	project := openProject(t)
	assert.Empty(t, project.CompilerPin())

	require.NoError(t, project.SetCompilerPin("0.13.1"))

	assert.Equal(t, "0.13.1", project.CompilerPin())
	reopened, err := deps.OpenProjectAt(project.Dir)
	require.NoError(t, err)
	assert.Equal(t, "0.13.1", reopened.CompilerPin())
}

func TestSetCompilerPin_ReportsAMissingManifest(t *testing.T) {
	t.Parallel()
	project := &deps.Project{File: filepath.Join(t.TempDir(), manifest.FileName), Manifest: &manifest.Manifest{}}

	require.Error(t, project.SetCompilerPin("0.13.1"))
	assert.Empty(t, project.CompilerPin())
}

func TestLock_ReadsAsEmptyBeforeTheFirstSave(t *testing.T) {
	t.Parallel()
	project := openProject(t)

	lock, err := project.Lock()

	require.NoError(t, err)
	assert.Empty(t, lock.Packages)
}

func TestSaveLock_RoundTrips(t *testing.T) {
	t.Parallel()
	project := openProject(t)
	lock := lockfile.New()
	lock.Packages = append(lock.Packages, lockfile.Entry{Import: "@local/cetz:0.1.0", Hash: "abc"})

	require.NoError(t, project.SaveLock(lock))

	got, err := project.Lock()
	require.NoError(t, err)
	require.Len(t, got.Packages, 1)
	assert.Equal(t, "@local/cetz:0.1.0", got.Packages[0].Import)
}
