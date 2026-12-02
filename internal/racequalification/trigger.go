package racequalification

import (
	"fmt"
	"slices"
)

const (
	// CurrentShardCount is the number of shards the race qualification is split
	// into. The workflow reads it from the trigger command so the shard matrix
	// and the aggregation can never disagree.
	//
	// Why 12. The commit that introduced the number (84157cfc) records no
	// reason, so the number was not derived from a measurement. It is kept
	// because the measurement below does not argue for a different one.
	//
	// Measured on the push to main that ran every shard green (workflow run
	// 46867615482, 2026-12-02, shard job minutes): 35, 41, 42, 44, 45, 45, 46,
	// 49, 50, 57, 70, 76. Total 600, mean 50, heaviest 76. The run's wall clock
	// is the heaviest shard, so it is 1.5 times the mean: the partition is
	// unbalanced, and the two heaviest shards (70 and 76) decide the wait.
	//
	// What follows from that:
	//   - Fewer shards do not lower cost: the total stays near 600 runner
	//     minutes, and the heaviest shard grows. Perfectly balanced 6 shards
	//     would run 100 minutes each, and at the observed 1.5 imbalance about
	//     150, close to the 180 minute job limit in ci.yml (an inference from
	//     the numbers above, not a measured run).
	//   - More shards lower wall clock only if the heaviest shard shrinks. A
	//     shard cannot be shorter than its longest top-level test, because the
	//     partition splits packages by top-level test and no further.
	//   - The cost that matters is how often the matrix runs, not how many
	//     shards it has. That is the trigger policy below: main always, a pull
	//     request only with the run-race label.
	//
	// Not measured: per-shard fixed cost (checkout, build, cache restore) and
	// the length of the longest single test. Re-measure before changing the
	// number, and look at the balance of the heaviest shards first.
	CurrentShardCount = 12

	// RunRaceLabel opts a pull request into the full race qualification.
	RunRaceLabel = "run-race"
)

// Event is the closed set of workflow events the trigger policy knows. An event
// outside it is an error, so a new trigger cannot silently skip the evidence.
type Event string

const (
	EventPullRequest      Event = "pull_request"
	EventPush             Event = "push"
	EventSchedule         Event = "schedule"
	EventWorkflowDispatch Event = "workflow_dispatch"
)

// ParseEvent accepts exactly the events the policy decides for.
func ParseEvent(raw string) (Event, error) {
	switch event := Event(raw); event {
	case EventPullRequest, EventPush, EventSchedule, EventWorkflowDispatch:
		return event, nil
	default:
		return "", fmt.Errorf("race trigger policy does not know event %q", raw)
	}
}

// TriggerRequest is what the workflow knows when it decides.
type TriggerRequest struct {
	Event  Event
	Ref    string
	Labels []string
}

// TriggerDecision says whether the full race qualification must run, and why.
type TriggerDecision struct {
	Run    bool
	Reason string
}

const mainRef = "refs/heads/main"

// DecideTrigger is the one place that decides when the race qualification
// runs. A push to main is the qualification of record (a release requires its
// aggregate for the exact SHA), and a manual dispatch or a schedule asks for it
// explicitly. An ordinary pull request push does not run it: it costs one runner
// per shard for a signal the author rarely needs on every commit, and the
// RunRaceLabel opts a pull request in.
func DecideTrigger(request TriggerRequest) TriggerDecision {
	switch request.Event {
	case EventPush:
		if request.Ref == mainRef {
			return TriggerDecision{Run: true, Reason: "push to main is the race qualification of record"}
		}
		return TriggerDecision{Reason: "push outside main does not run the race qualification"}
	case EventWorkflowDispatch:
		return TriggerDecision{Run: true, Reason: "manual dispatch runs the race qualification"}
	case EventSchedule:
		return TriggerDecision{Run: true, Reason: "scheduled run runs the race qualification"}
	case EventPullRequest:
		if slices.Contains(request.Labels, RunRaceLabel) {
			return TriggerDecision{Run: true, Reason: "pull request carries the " + RunRaceLabel + " label"}
		}
		return TriggerDecision{Reason: "pull request without the " + RunRaceLabel + " label skips the race qualification"}
	default:
		return TriggerDecision{Reason: "unknown event does not run the race qualification"}
	}
}

// ShardIndexes lists every shard index of the current partition, in order.
func ShardIndexes() []int {
	indexes := make([]int, CurrentShardCount)
	for index := range indexes {
		indexes[index] = index
	}
	return indexes
}
