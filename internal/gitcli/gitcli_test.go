package gitcli_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/npikall/gotpm/internal/gitcli"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMain detaches every git invocation in this package from the developer's
// own git configuration, which could otherwise sign commits, rename the
// initial branch or fail for want of an identity.
func TestMain(m *testing.M) {
	os.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	os.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")
	os.Exit(m.Run())
}

// TestDiverged covers the predicate that decides whether publish may reset a
// package branch onto the fork. Only the last case may reset: a branch behind
// the fork fast-forwards, and one merely ahead holds an unpushed commit.
func TestDiverged(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name              string
		localExtraCommits int
		forkExtraCommits  int
		want              bool
	}{
		{name: "identical", want: false},
		{name: "behind the fork", forkExtraCommits: 1, want: false},
		{name: "ahead of the fork", localExtraCommits: 1, want: false},
		{name: "diverged", localExtraCommits: 1, forkExtraCommits: 1, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := repoWithBranchAndRemoteRef(t, "foo-0.1.0", tt.localExtraCommits, tt.forkExtraCommits)
			assert.Equal(t, tt.want, gitcli.Diverged(dir, "foo-0.1.0"))
		})
	}
}

// repoWithBranchAndRemoteRef builds a repo holding branch and a stand-in
// refs/remotes/origin/<branch>, forked from a common commit and then advanced
// by the given number of commits on each side.
func repoWithBranchAndRemoteRef(t *testing.T, branch string, local, fork int) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q", "-b", "main")
	runGit(t, dir, "config", "user.email", "test@test.com")
	runGit(t, dir, "config", "user.name", "test")
	runGit(t, dir, "commit", "-q", "--allow-empty", "-m", "initial commit")

	runGit(t, dir, "checkout", "-q", "-b", "fork-side")
	for i := range fork {
		runGit(t, dir, "commit", "-q", "--allow-empty", "-m", "fork commit "+string(rune('a'+i)))
	}
	runGit(t, dir, "update-ref", "refs/remotes/origin/"+branch, "fork-side")

	runGit(t, dir, "checkout", "-q", "-B", branch, "main")
	for i := range local {
		runGit(t, dir, "commit", "-q", "--allow-empty", "-m", "local commit "+string(rune('a'+i)))
	}
	return dir
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), "git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	require.NoErrorf(t, err, "git %v: %s", args, out)
}

func TestClone(t *testing.T) {
	t.Parallel()
	origin := repoWithBranchAndRemoteRef(t, "foo-0.1.0", 0, 0)
	dest := filepath.Join(t.TempDir(), "clone")

	require.NoError(t, gitcli.Clone("file://"+origin, dest))

	assert.DirExists(t, filepath.Join(dest, ".git"))
}

func TestClone_ReportsGitsOutput(t *testing.T) {
	t.Parallel()

	err := gitcli.Clone("file://"+filepath.Join(t.TempDir(), "missing"), filepath.Join(t.TempDir(), "clone"))

	require.ErrorContains(t, err, "git clone")
}

func TestSetUpstream(t *testing.T) {
	t.Parallel()
	dir := repoWithBranchAndRemoteRef(t, "foo-0.1.0", 0, 0)
	require.False(t, gitcli.TracksOwnBranch(dir, "foo-0.1.0"))

	require.NoError(t, gitcli.SetUpstream(dir, "foo-0.1.0"))

	assert.True(t, gitcli.TracksOwnBranch(dir, "foo-0.1.0"))
}

func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), "git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	require.NoErrorf(t, err, "git %v: %s", args, out)
	return strings.TrimSpace(string(out))
}

// originWithFile builds a repo whose main branch holds one commit with
// pkg/a.txt and other/b.txt.
func originWithFile(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q", "-b", "main")
	runGit(t, dir, "config", "user.email", "test@test.com")
	runGit(t, dir, "config", "user.name", "test")
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "pkg"), 0o750))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "other"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "pkg", "a.txt"), []byte("a"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "other", "b.txt"), []byte("b"), 0o600))
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-q", "-m", "initial commit")
	return dir
}

// fullCloneOf clones origin completely, with an identity for committing.
func fullCloneOf(t *testing.T, origin string) string {
	t.Helper()
	dest := filepath.Join(t.TempDir(), "clone")
	runGit(t, t.TempDir(), "clone", "-q", origin, dest)
	runGit(t, dest, "config", "user.email", "test@test.com")
	runGit(t, dest, "config", "user.name", "test")
	return dest
}

func TestHasMain(t *testing.T) {
	t.Parallel()
	origin := originWithFile(t)

	assert.False(t, gitcli.HasMain(origin), "a repo without an origin has no origin/main")
	assert.True(t, gitcli.HasMain(fullCloneOf(t, origin)))
}

func TestFetch_BringsInNewCommitsOfMain(t *testing.T) {
	t.Parallel()
	origin := originWithFile(t)
	clone := fullCloneOf(t, origin)
	runGit(t, origin, "commit", "-q", "--allow-empty", "-m", "second commit")

	require.NoError(t, gitcli.Fetch(clone))

	assert.Equal(t, gitOutput(t, origin, "rev-parse", "main"), gitOutput(t, clone, "rev-parse", "origin/main"))
}

func TestFetch_ReportsGitsOutput(t *testing.T) {
	t.Parallel()

	err := gitcli.Fetch(originWithFile(t))

	require.ErrorContains(t, err, "git fetch origin")
}

func TestFetchBranch_BringsInOnlyThatBranch(t *testing.T) {
	t.Parallel()
	origin := originWithFile(t)
	clone := fullCloneOf(t, origin)
	runGit(t, origin, "branch", "foo-0.1.0")

	require.NoError(t, gitcli.FetchBranch(clone, "foo-0.1.0"))

	assert.Equal(t, gitOutput(t, origin, "rev-parse", "foo-0.1.0"), gitOutput(t, clone, "rev-parse", "origin/foo-0.1.0"))
}

func TestFetchBranch_FailsForAMissingBranch(t *testing.T) {
	t.Parallel()
	clone := fullCloneOf(t, originWithFile(t))

	require.Error(t, gitcli.FetchBranch(clone, "nope"))
}

func TestMergeFFOnly(t *testing.T) {
	t.Parallel()
	origin := originWithFile(t)
	clone := fullCloneOf(t, origin)
	runGit(t, origin, "commit", "-q", "--allow-empty", "-m", "second commit")
	require.NoError(t, gitcli.Fetch(clone))

	require.NoError(t, gitcli.MergeFFOnly(clone, "main"))

	assert.Equal(t, gitOutput(t, origin, "rev-parse", "main"), gitOutput(t, clone, "rev-parse", "HEAD"))
}

func TestMergeFFOnly_RefusesADivergedBranch(t *testing.T) {
	t.Parallel()
	origin := originWithFile(t)
	clone := fullCloneOf(t, origin)
	runGit(t, origin, "commit", "-q", "--allow-empty", "-m", "upstream commit")
	runGit(t, clone, "commit", "-q", "--allow-empty", "-m", "local commit")
	require.NoError(t, gitcli.Fetch(clone))

	require.Error(t, gitcli.MergeFFOnly(clone, "main"))
}

func TestResetHard_DiscardsLocalCommitsAndChanges(t *testing.T) {
	t.Parallel()
	clone := fullCloneOf(t, originWithFile(t))
	start := gitOutput(t, clone, "rev-parse", "HEAD")
	runGit(t, clone, "commit", "-q", "--allow-empty", "-m", "local commit")
	file := filepath.Join(clone, "pkg", "a.txt")
	require.NoError(t, os.WriteFile(file, []byte("edited"), 0o600))

	require.NoError(t, gitcli.ResetHard(clone, start))

	assert.Equal(t, start, gitOutput(t, clone, "rev-parse", "HEAD"))
	content, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "a", string(content))
}

func TestResetHard_FailsForAnUnknownRevision(t *testing.T) {
	t.Parallel()
	clone := fullCloneOf(t, originWithFile(t))

	require.Error(t, gitcli.ResetHard(clone, "no-such-rev"))
}

func TestBranchExists(t *testing.T) {
	t.Parallel()
	clone := fullCloneOf(t, originWithFile(t))
	runGit(t, clone, "branch", "foo-0.1.0")

	assert.True(t, gitcli.BranchExists(clone, "foo-0.1.0"))
	assert.False(t, gitcli.BranchExists(clone, "bar-0.1.0"))
}

func TestSparseCheckoutSet_ScopesTheWorktreeToThePath(t *testing.T) {
	t.Parallel()
	clone := fullCloneOf(t, originWithFile(t))

	require.NoError(t, gitcli.SparseCheckoutSet(clone, "pkg"))

	assert.FileExists(t, filepath.Join(clone, "pkg", "a.txt"))
	assert.NoFileExists(t, filepath.Join(clone, "other", "b.txt"))
}

func TestCheckoutNewBranch_CreatesFromBaseAndDiscardsWorktreeState(t *testing.T) {
	t.Parallel()
	clone := fullCloneOf(t, originWithFile(t))
	file := filepath.Join(clone, "pkg", "a.txt")
	require.NoError(t, os.WriteFile(file, []byte("edited"), 0o600))

	require.NoError(t, gitcli.CheckoutNewBranch(clone, "foo-0.1.0", "origin/main"))

	assert.Equal(t, "foo-0.1.0", gitOutput(t, clone, "branch", "--show-current"))
	content, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "a", string(content))
}

func TestCheckoutNewBranch_FailsForAnUnknownBase(t *testing.T) {
	t.Parallel()
	clone := fullCloneOf(t, originWithFile(t))

	require.Error(t, gitcli.CheckoutNewBranch(clone, "foo-0.1.0", "no-such-base"))
}

func TestCheckoutBranch(t *testing.T) {
	t.Parallel()
	clone := fullCloneOf(t, originWithFile(t))
	runGit(t, clone, "branch", "foo-0.1.0")

	require.NoError(t, gitcli.CheckoutBranch(clone, "foo-0.1.0"))

	assert.Equal(t, "foo-0.1.0", gitOutput(t, clone, "branch", "--show-current"))
}

func TestCheckoutBranch_FailsForAMissingBranch(t *testing.T) {
	t.Parallel()
	clone := fullCloneOf(t, originWithFile(t))

	require.Error(t, gitcli.CheckoutBranch(clone, "nope"))
}

func TestAddAndCommit(t *testing.T) {
	t.Parallel()
	clone := fullCloneOf(t, originWithFile(t))
	require.NoError(t, os.WriteFile(filepath.Join(clone, "pkg", "new.txt"), []byte("new"), 0o600))

	require.NoError(t, gitcli.Add(clone, "pkg/new.txt"))
	require.NoError(t, gitcli.Commit(clone, "add new file"))

	assert.Equal(t, "add new file", gitOutput(t, clone, "log", "-1", "--format=%s"))
	assert.Equal(t, "pkg/new.txt", gitOutput(t, clone, "show", "--name-only", "--format=", "HEAD"))
}

func TestAdd_FailsForAMissingPath(t *testing.T) {
	t.Parallel()
	clone := fullCloneOf(t, originWithFile(t))

	require.Error(t, gitcli.Add(clone, "no-such-file"))
}

func TestCommit_FailsWithNothingStaged(t *testing.T) {
	t.Parallel()
	clone := fullCloneOf(t, originWithFile(t))

	require.ErrorContains(t, gitcli.Commit(clone, "empty"), "git commit")
}

func TestPush_UpdatesTheSameNamedRemoteBranch(t *testing.T) {
	t.Parallel()
	origin := originWithFile(t)
	clone := fullCloneOf(t, origin)
	require.NoError(t, gitcli.CheckoutNewBranch(clone, "foo-0.1.0", "origin/main"))
	runGit(t, clone, "commit", "-q", "--allow-empty", "-m", "package commit")

	require.NoError(t, gitcli.Push(clone, "foo-0.1.0"))

	assert.Equal(t, gitOutput(t, clone, "rev-parse", "HEAD"), gitOutput(t, origin, "rev-parse", "foo-0.1.0"))
}

func TestPush_FailsForAMissingBranch(t *testing.T) {
	t.Parallel()
	clone := fullCloneOf(t, originWithFile(t))

	require.Error(t, gitcli.Push(clone, "nope"))
}
