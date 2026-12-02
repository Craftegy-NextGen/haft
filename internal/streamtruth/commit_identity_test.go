package streamtruth

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	sashml       = "sashml@users.noreply.github.com"
	sashmlWebID  = "3776566+sashml@users.noreply.github.com"
	crafteng     = "317125206+crafteng@users.noreply.github.com"
	githubWebBot = "noreply@github.com"
)

// foreignIdentities runs the Hygiene identity filter: each line is "author-email committer-email",
// and the output is every address that may not appear on a commit.
func foreignIdentities(t *testing.T, commits ...string) string {
	t.Helper()

	return runIdentityFilter(t, "identity", commits...)
}

// attributionLines runs the same filter over commit message lines and returns the lines that may not appear.
func attributionLines(t *testing.T, lines ...string) string {
	t.Helper()

	return runIdentityFilter(t, "message", lines...)
}

func runIdentityFilter(t *testing.T, mode string, commits ...string) string {
	t.Helper()

	if _, err := exec.LookPath("awk"); err != nil {
		t.Skip("awk is unavailable")
	}
	input := filepath.Join(t.TempDir(), "commits")
	if err := os.WriteFile(input, []byte(strings.Join(commits, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(truthRepoRoot(t), "scripts", "ci", "foreign-identities.awk")
	output, err := exec.Command("awk", "-v", "mode="+mode, "-f", script, input).CombinedOutput()
	if err != nil {
		t.Fatalf("awk: %v\n%s", err, output)
	}
	return string(output)
}

func TestCommitIdentityAcceptsTheTwoAccountsAndTheirIdPrefixedAddresses(t *testing.T) {
	t.Parallel()

	got := foreignIdentities(t,
		sashml+" "+sashml,
		crafteng+" "+crafteng,
		sashmlWebID+" "+sashml,
	)
	if got != "" {
		t.Fatalf("foreign = %q, want none", got)
	}
}

func TestCommitIdentityAcceptsAGitHubWebSquashOfAnAllowedAuthor(t *testing.T) {
	t.Parallel()

	// The web UI and the merge API commit a squash as the GitHub bot, authored by the account.
	if got := foreignIdentities(t, sashmlWebID+" "+githubWebBot); got != "" {
		t.Fatalf("foreign = %q, want none", got)
	}
}

func TestCommitIdentityRejectsAForeignAuthor(t *testing.T) {
	t.Parallel()

	got := foreignIdentities(t, "someone@example.com "+sashml)
	if got != "someone@example.com\n" {
		t.Fatalf("foreign = %q", got)
	}
}

func TestCommitIdentityRejectsTheGitHubBotAsAuthor(t *testing.T) {
	t.Parallel()

	got := foreignIdentities(t, githubWebBot+" "+githubWebBot)
	if got != githubWebBot+"\n" {
		t.Fatalf("a commit authored by the bot passed: %q", got)
	}
}

func TestCommitIdentityRejectsAForeignCommitter(t *testing.T) {
	t.Parallel()

	got := foreignIdentities(t, sashml+" someone@example.com")
	if got != "someone@example.com\n" {
		t.Fatalf("foreign = %q", got)
	}
}

func TestHygieneUsesTheIdentityFilter(t *testing.T) {
	workflow := readTruthRepoFile(t, ".github/workflows/cross-platform.yml")
	if !strings.Contains(workflow, "scripts/ci/foreign-identities.awk") {
		t.Fatal("cross-platform.yml does not use the identity filter")
	}
}

func TestAttributionAcceptsACoAuthorTrailerNamingAnAllowedAccount(t *testing.T) {
	t.Parallel()

	// The web UI adds these trailers when it squashes a pull request.
	got := attributionLines(t,
		"Co-authored-by: sashml <"+sashml+">",
		"co-authored-by: Sash <"+sashmlWebID+">",
		"Co-authored-by: crafteng <"+crafteng+">",
		"an ordinary line",
	)
	if got != "" {
		t.Fatalf("attribution = %q, want none", got)
	}
}

func TestAttributionRejectsAForeignCoAuthor(t *testing.T) {
	t.Parallel()

	line := "Co-authored-by: Claude <noreply@anthropic.com>"
	if got := attributionLines(t, line); got != line+"\n" {
		t.Fatalf("attribution = %q", got)
	}
}

func TestAttributionRejectsALineThatStartsWithGeneratedWith(t *testing.T) {
	t.Parallel()

	line := "Generated with a tool, by " + sashml
	if got := attributionLines(t, line); got != line+"\n" {
		t.Fatalf("attribution = %q", got)
	}
}

func TestAttributionAcceptsProseThatOnlyMentionsTheWords(t *testing.T) {
	t.Parallel()

	got := attributionLines(t,
		"rejects a 'Generated with' line in mode=message",
		"the filter still rejects Generated with lines",
	)
	if got != "" {
		t.Fatalf("attribution = %q, want none", got)
	}
}

func TestAttributionRejectsAGeneratedWithLineAfterAnEmoji(t *testing.T) {
	t.Parallel()

	line := "\U0001F916 Generated with [a tool](https://example.com)"
	if got := attributionLines(t, line); got != line+"\n" {
		t.Fatalf("attribution = %q", got)
	}
}
