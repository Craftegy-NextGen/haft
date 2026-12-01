package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunWritesGitHubOutputLines(t *testing.T) {
	var out bytes.Buffer
	err := run([]string{"--event", "push", "--ref", "refs/heads/main"}, &out)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	got := out.String()
	for _, want := range []string{
		"run_race=true\n",
		"reason=push to main is the race qualification of record\n",
		"shard_count=12\n",
		"shard_indexes=[0,1,2,3,4,5,6,7,8,9,10,11]\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q:\n%s", want, got)
		}
	}
}

func TestRunSkipsAnOrdinaryPullRequest(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--event", "pull_request", "--ref", "refs/pull/10/merge", "--labels", "bug,windows"}, &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), "run_race=false\n") {
		t.Fatalf("an unlabelled pull request must skip:\n%s", out.String())
	}
}

func TestRunOptsInWithTheLabel(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--event", "pull_request", "--labels", "bug,run-race"}, &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), "run_race=true\n") {
		t.Fatalf("the run-race label must opt in:\n%s", out.String())
	}
}

func TestRunRejectsWhatItCannotDecide(t *testing.T) {
	cases := map[string][]string{
		"unknown event":       {"--event", "release"},
		"missing event":       {},
		"positional argument": {"--event", "push", "extra"},
	}
	for name, args := range cases {
		var out bytes.Buffer
		if err := run(args, &out); err == nil {
			t.Errorf("%s: run accepted %v", name, args)
		}
		if out.Len() != 0 {
			t.Errorf("%s: a failed decision must write no output, wrote %q", name, out.String())
		}
	}
}
