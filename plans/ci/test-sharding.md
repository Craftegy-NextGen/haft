# CI test sharding: design

Status: proposed. Refs #11. Scope: ci.yml `Test & Build` first; cross-platform.yml later.

## Problem

A Linux test leg takes about 33 minutes. One run measured (PR 13 head, 171 packages):

| package | seconds |
|---|---|
| internal/cli | 1506 |
| internal/fpfrefresh | 362 |
| internal/projecttypeenvselectioneffect/sqlite | 318 |
| db | 257 |
| everything else (167 packages) | about 1175 together |

Sum of package time is 3618 s on a 4 core runner, so the lower bound is about 905 s. The
observed critical path is `internal/cli` alone, 1506 s.

internal/cli has 1009 top-level tests and 515 `t.Parallel()` calls, yet from the event
timestamps (run/cont to pause/pass segments only) the average concurrency is 1.04 and exactly one
test is active for 97% of the 1506 s. It is a serial chain in practice.

## Premise attacked

"A package is the unit of parallelism." `go test` runs packages in parallel and the tests inside a
package mostly in series. Remove that assignment: for the packages that dominate, the unit becomes
the top-level test. The repository already has this concept for the race contour
(`racequalification.Discovery.SplitPackages`, `CurrentSplitPackagePaths`).

Consequence: the number of runners is not the main lever. Splitting the serial chain across
processes on the one 4 core runner gets close to the CPU bound. Extra runners only add checkout,
module download and compile cost per runner.

## Decisions

1. One partitioner. `racequalification.Build` (pure, round robin over name sorted items, digest
   validated) is the only place that assigns work. Nothing new assigns.
2. One discovery. It moves out of `cmd/race-shard` (package main) into
   `internal/racequalification/discovery` behind a small `Output(ctx, name, args...)` interface,
   parameterised by `race bool` (the race contour passes true, so its behaviour is unchanged).
   Tests pin that move first.
3. A new thin command `cmd/test-shard` for the plain test contour. It owns only what differs:
   no `-race`, coverage profile per command, concurrent execution of K shards inside one process,
   a merged coverage profile. The pure core builds argv from a shard. The shell runs processes.
4. Shape now is "all shards in one job" (`--shard-count K --parallelism K`). The same command
   supports `--shard-index i` so a matrix is a later flag change, not a rewrite.
5. K is a workflow constant with a recorded rationale: 4 (the CPU count), until a measured run says
   otherwise.

## Data shape

```
Discovery (whole packages, split packages with their top-level tests)
  -> racequalification.Build(discovery, K) -> Plan{ShardCount, Shards[K]{Work[]}}
  -> shardCommands(shard) -> []Command{Argv, CoverFile}      (pure)
       whole packages of the shard: ONE `go test` call listing them
       each split package of the shard: one call with -run '^(A|B|C)$'
  -> run concurrently, K at a time, output prefixed per command
  -> merge coverage profiles -> coverage.out
```

## What must stay lossless

* Every discovered work item runs exactly once. Proved by the plan (Build/Validate) and by a test
  that unions the argv of all shards and compares it with the discovery.
* The skip pattern `^TestP13ConsolidatedAcceptance$` is on every command.
* Any command failing makes the run fail; no output is dropped (failing tests print in full).
* The merged coverage profile has the same statement set as the single call it replaces.
* Desktop packages stay excluded as today.

## Not changed

`race-shard`, the race plan, the `race-aggregate-<sha>` artifact and `release.yml`. The release
gate reads the workflow run conclusion plus the race aggregate, so job structure is free.

## Later phases (separate PRs)

* Single Linux head run per commit. `Test & Build` (ci.yml) and `linux tests (head)`
  (cross-platform.yml) run the same suite on the same tree. GitHub has no cross workflow `needs`,
  so the comparison must live where the head result lives (ci.yml) or the head result must be
  uploaded as an artifact and the compare must wait for it (`workflow_run`). This is a design
  choice, not an edit.
* Cache the base tree result by `BASE_SHA` plus Go version. Needs the same artifact format as
  above.

## Verification plan

* Local: unit tests for the pure core, a fake executor test for the runner, coverage merge tests.
* CI: the PR's own run. Success means `Test & Build` wall time drops and the coverage upload is
  unchanged. K and the estimate (about 15 to 20 minutes) are tuned from that run.
