package simulation

import "container/heap"

type EventKind string

const (
	Tick         EventKind = "tick"
	EndDustStorm EventKind = "end_dust_storm"
)

type ScheduledEvent struct {
	At       int64
	Kind     EventKind
	Data     map[string]any
	sequence uint64
}

type eventQueue []ScheduledEvent

func (q eventQueue) Len() int { return len(q) }
func (q eventQueue) Less(i, j int) bool {
	if q[i].At == q[j].At {
		return q[i].sequence < q[j].sequence
	}
	return q[i].At < q[j].At
}
func (q eventQueue) Swap(i, j int)     { q[i], q[j] = q[j], q[i] }
func (q *eventQueue) Push(x any)       { *q = append(*q, x.(ScheduledEvent)) }
func (q *eventQueue) Pop() any         { old := *q; n := len(old); x := old[n-1]; *q = old[:n-1]; return x }
func pop(q *eventQueue) ScheduledEvent { return heap.Pop(q).(ScheduledEvent) }
