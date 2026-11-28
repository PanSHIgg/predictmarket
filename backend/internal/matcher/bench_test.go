package matcher

import (
	"strconv"
	"testing"

	"predictmarket/internal/protocol"
)

// BenchmarkMixedWorkload measures one sequenced Apply call under a cyclic mixed
// load of resting-order placement, matching placement, settlement completion,
// passive placement, cancellation, and time advancement. Commands are built
// before the timer starts; the engine is reset outside the timed section once
// per 512-command cycle so order hashes can be reused deterministically.
//
// Reference result on the development WSL host (12th Gen Intel Core i7-12700H,
// linux/amd64, Go benchmark -benchtime=1s -count=3): 944.1-956.2 ns/op,
// 965 B/op, 11 allocs/op.
func BenchmarkMixedWorkload(b *testing.B) {
	initial, commands := buildBenchmarkCommandCycle(b, 512)
	e, err := RestoreSnapshot(initial)
	if err != nil {
		b.Fatalf("restore initial benchmark snapshot: %v", err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		index := i % len(commands)
		if index == 0 && i != 0 {
			b.StopTimer()
			e, err = RestoreSnapshot(initial)
			if err != nil {
				b.Fatalf("restore cyclic benchmark snapshot: %v", err)
			}
			b.StartTimer()
		}
		if _, err := e.Apply(commands[index]); err != nil {
			b.Fatalf("benchmark apply index %d seq %d: %v", index, commands[index].Seq, err)
		}
	}
}

func buildBenchmarkCommandCycle(b *testing.B, target int) (Snapshot, []Command) {
	b.Helper()
	conditionID := "bench-condition"
	e := NewEngine(conditionID)
	initial := e.Snapshot()
	commands := make([]Command, 0, target)
	var seq uint64
	at := int64(20_000)
	deadline := at + 1_000_000

	appendCmd := func(cmd Command) Output {
		cmd.Seq = seq + 1
		cmd.AtUnix = at
		cmd.ConditionID = conditionID
		out, err := e.Apply(cmd)
		if err != nil {
			b.Fatalf("build benchmark command seq %d: %v", cmd.Seq, err)
		}
		if out.Rejected != "" {
			b.Fatalf("build benchmark command seq %d rejected: %s", cmd.Seq, out.Rejected)
		}
		seq = cmd.Seq
		commands = append(commands, cmd)
		return out
	}

	appendCmd(Command{
		Kind:  protocol.PlaceCommand,
		Place: makePlace("bench-maker", "bench-maker-account", YES, protocol.Sell, 50, 1_000_000, deadline, GTC),
	})

	cycle := 0
	for len(commands)+5 <= target {
		cycle++
		suffix := strconv.Itoa(cycle)

		matched := appendCmd(Command{
			Kind:  protocol.PlaceCommand,
			Place: makePlace("bench-taker-"+suffix, "bench-taker-account", YES, protocol.Buy, 60, 2, deadline, GTC),
		})
		if len(matched.Intents) == 0 {
			b.Fatalf("benchmark matching placement produced no intent at cycle %d", cycle)
		}

		appendCmd(Command{
			Kind:       protocol.SettlementCommand,
			Settlement: &SettlementResultInput{BatchID: matched.Intents[0].BatchID, Status: protocol.Confirmed},
		})

		passiveHash := "bench-passive-" + suffix
		appendCmd(Command{
			Kind:  protocol.PlaceCommand,
			Place: makePlace(passiveHash, "bench-passive-account", YES, protocol.Buy, 40, 1, deadline, GTC),
		})
		appendCmd(Command{Kind: protocol.CancelCommand, OrderHash: passiveHash})

		at++
		appendCmd(Command{Kind: protocol.ExpireCommand})
	}
	for len(commands) < target {
		at++
		appendCmd(Command{Kind: protocol.ExpireCommand})
	}
	return initial, commands
}
