package racequalification

import (
	"slices"
	"testing"
)

func TestDecideTriggerRunsWhereTheEvidenceIsRequired(t *testing.T) {
	cases := []struct {
		name    string
		request TriggerRequest
		wantRun bool
	}{
		{"push to main is the qualification of record", TriggerRequest{Event: EventPush, Ref: "refs/heads/main"}, true},
		{"push to another branch is not", TriggerRequest{Event: EventPush, Ref: "refs/heads/feature"}, false},
		{"manual dispatch runs", TriggerRequest{Event: EventWorkflowDispatch, Ref: "refs/heads/feature"}, true},
		{"schedule runs", TriggerRequest{Event: EventSchedule, Ref: "refs/heads/main"}, true},
		{"pull request without the label does not", TriggerRequest{Event: EventPullRequest, Ref: "refs/pull/10/merge"}, false},
		{"pull request with unrelated labels does not", TriggerRequest{Event: EventPullRequest, Labels: []string{"bug", "windows"}}, false},
		{"pull request with the label runs", TriggerRequest{Event: EventPullRequest, Labels: []string{"bug", RunRaceLabel}}, true},
	}
	for _, tc := range cases {
		decision := DecideTrigger(tc.request)
		if decision.Run != tc.wantRun {
			t.Errorf("%s: Run = %v, want %v (%s)", tc.name, decision.Run, tc.wantRun, decision.Reason)
		}
		if decision.Reason == "" {
			t.Errorf("%s: a decision must say why", tc.name)
		}
	}
}

func TestDecideTriggerLabelMatchIsExact(t *testing.T) {
	for _, label := range []string{"run-race ", "Run-Race", "run-race-later", "race"} {
		decision := DecideTrigger(TriggerRequest{Event: EventPullRequest, Labels: []string{label}})
		if decision.Run {
			t.Errorf("label %q must not opt a pull request in", label)
		}
	}
}

func TestParseEventIsClosed(t *testing.T) {
	for _, raw := range []string{"pull_request", "push", "schedule", "workflow_dispatch"} {
		event, err := ParseEvent(raw)
		if err != nil || string(event) != raw {
			t.Errorf("ParseEvent(%q) = %q, %v", raw, event, err)
		}
	}
	for _, raw := range []string{"", "release", "pull_request_target", "Push"} {
		if _, err := ParseEvent(raw); err == nil {
			t.Errorf("ParseEvent(%q) accepted an event the policy does not know", raw)
		}
	}
}

func TestShardIndexesCoverTheCurrentShardCountExactly(t *testing.T) {
	indexes := ShardIndexes()
	if len(indexes) != CurrentShardCount {
		t.Fatalf("len(ShardIndexes()) = %d, want %d", len(indexes), CurrentShardCount)
	}
	want := make([]int, CurrentShardCount)
	for index := range want {
		want[index] = index
	}
	if !slices.Equal(indexes, want) {
		t.Fatalf("ShardIndexes() = %v, want %v", indexes, want)
	}
}
