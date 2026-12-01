package racequalification

import (
	"fmt"
	"slices"
)

const (
	// CurrentShardCount is the number of shards the race qualification is split
	// into. The workflow reads it from the trigger command so the shard matrix
	// and the aggregation can never disagree.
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
