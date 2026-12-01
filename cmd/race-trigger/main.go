// Command race-trigger decides whether the full race qualification runs for a
// workflow event and prints the answer as GitHub Actions output lines, so the
// workflow holds no policy of its own:
//
//	go run ./cmd/race-trigger --event "$EVENT" --ref "$REF" --labels "$LABELS" >> "$GITHUB_OUTPUT"
//
// It also prints the shard count and indexes, so the shard matrix and the
// aggregation read one source. An event it does not know is an error.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/m0n0x41d/haft/internal/racequalification"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "race-trigger: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("race-trigger", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	rawEvent := flags.String("event", "", "workflow event name (github.event_name)")
	ref := flags.String("ref", "", "git ref (github.ref)")
	labels := flags.String("labels", "", "comma-separated pull request label names")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("race-trigger accepts no positional arguments")
	}
	event, err := racequalification.ParseEvent(*rawEvent)
	if err != nil {
		return err
	}
	decision := racequalification.DecideTrigger(racequalification.TriggerRequest{
		Event:  event,
		Ref:    *ref,
		Labels: splitLabels(*labels),
	})
	indexes, err := json.Marshal(racequalification.ShardIndexes())
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(
		stdout,
		"run_race=%t\nreason=%s\nshard_count=%d\nshard_indexes=%s\n",
		decision.Run,
		decision.Reason,
		racequalification.CurrentShardCount,
		indexes,
	)
	return err
}

func splitLabels(raw string) []string {
	if raw == "" {
		return nil
	}
	return strings.Split(raw, ",")
}
