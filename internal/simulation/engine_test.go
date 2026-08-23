package simulation

import (
	"context"
	"reflect"
	"testing"

	"github.com/dmitryapareev/marsgrid/internal/domain"
	"github.com/dmitryapareev/marsgrid/internal/event"
	"github.com/dmitryapareev/marsgrid/internal/scheduler"
)

func bareEngine() *Engine {
	return New("sim", "colony", &domain.State{Systems: map[string]*domain.System{}, Resources: map[domain.ResourceType]*domain.Resource{}, ActiveFailures: map[string]domain.ActiveFailure{}}, event.NewMemoryBus(), scheduler.Priority{})
}

func TestEventsExecuteByTimeAndStableOrder(t *testing.T) {
	e := bareEngine()
	var got []string
	e.Handle("test", func(_ context.Context, _ *Engine, se ScheduledEvent) error {
		got = append(got, se.Data["name"].(string))
		return nil
	})
	e.Schedule(3, "test", map[string]any{"name": "third"})
	e.Schedule(1, "test", map[string]any{"name": "first"})
	e.Schedule(1, "test", map[string]any{"name": "second"})
	if err := e.Run(context.Background(), 3); err != nil {
		t.Fatal(err)
	}
	if want := []string{"first", "second", "third"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if e.State.VirtualTime != 3 {
		t.Fatalf("virtual time=%d", e.State.VirtualTime)
	}
}

func TestHandlerCanScheduleEvent(t *testing.T) {
	e := bareEngine()
	count := 0
	e.Handle("add", func(_ context.Context, e *Engine, _ ScheduledEvent) error {
		count++
		if count == 1 {
			e.Schedule(2, "add", nil)
		}
		return nil
	})
	e.Schedule(1, "add", nil)
	if err := e.Run(context.Background(), 2); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("count=%d", count)
	}
}

func TestDustStormFailureAndRecovery(t *testing.T) {
	e := bareEngine()
	solar := &domain.System{ID: "solar", Type: domain.SolarFarm, Status: domain.Healthy, Efficiency: 1, Health: 1}
	e.State.Systems[solar.ID] = solar
	if err := e.StartDustStorm(context.Background(), 2, .7); err != nil {
		t.Fatal(err)
	}
	if solar.Efficiency < .299 || solar.Efficiency > .301 {
		t.Fatalf("efficiency=%v", solar.Efficiency)
	}
	if err := e.Run(context.Background(), 2); err != nil {
		t.Fatal(err)
	}
	if solar.Efficiency != 1 || solar.Status != domain.Healthy {
		t.Fatalf("not restored: %#v", solar)
	}
}

func TestSystemFailureAndRecovery(t *testing.T) {
	e := bareEngine()
	s := &domain.System{ID: "x", Status: domain.Healthy, Efficiency: 1, Health: 1}
	e.State.Systems[s.ID] = s
	if err := e.FailSystem(context.Background(), s.ID); err != nil {
		t.Fatal(err)
	}
	if s.Status != domain.Failed {
		t.Fatal("not failed")
	}
	if err := e.RecoverSystem(context.Background(), s.ID); err != nil {
		t.Fatal(err)
	}
	if s.Status != domain.Healthy {
		t.Fatal("not recovered")
	}
}
