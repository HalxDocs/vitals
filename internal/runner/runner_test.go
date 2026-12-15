package runner

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Inengs/vitals/internal/check"
	"github.com/Inengs/vitals/internal/config"
)

type mockCheck struct {
	name string
	run  func(context.Context) check.Result
}

func (m *mockCheck) Run(ctx context.Context) check.Result {
	return m.run(ctx)
}

func TestRunPreservesOrder(t *testing.T) {
	configured := []config.ConfiguredCheck{
		{Check: &mockCheck{name: "first", run: func(context.Context) check.Result {
			return check.Result{Name: "first", Status: check.Pass}
		}}},
		{Check: &mockCheck{name: "second", run: func(context.Context) check.Result {
			return check.Result{Name: "second", Status: check.Pass}
		}}},
	}

	results := Run(context.Background(), configured, 2, time.Second)

	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}

	if results[0].Name != "first" || results[1].Name != "second" {
		t.Errorf("results are out of order: %+v", results)
	}
}

func TestRunEmptyChecks(t *testing.T) {
	results := Run(context.Background(), nil, 2, time.Second)

	if len(results) != 0 {
		t.Errorf("got %d results, want 0", len(results))
	}
}

func TestRunPanicRecovery(t *testing.T) {
	configured := []config.ConfiguredCheck{
		{Check: &mockCheck{run: func(context.Context) check.Result {
			panic("test panic")
		}}},
	}

	results := Run(context.Background(), configured, 1, time.Second)

	if results[0].Status != check.Fail {
		t.Errorf("Status = %v, want Fail", results[0].Status)
	}
}

func TestRunTimeout(t *testing.T) {
	configured := []config.ConfiguredCheck{
		{Check: &mockCheck{run: func(ctx context.Context) check.Result {
			<-ctx.Done()
			return check.Result{Name: "slow", Status: check.Pass}
		}}},
	}

	results := Run(context.Background(), configured, 1, 20*time.Millisecond)

	if results[0].Status != check.Fail {
		t.Errorf("Status = %v, want Fail", results[0].Status)
	}
}

func TestRunWorkerLimit(t *testing.T) {
	var active atomic.Int32
	var maximum atomic.Int32

	configured := make([]config.ConfiguredCheck, 8)

	for i := range configured {
		configured[i].Check = &mockCheck{
			run: func(ctx context.Context) check.Result {
				current := active.Add(1)

				for {
					old := maximum.Load()
					if current <= old || maximum.CompareAndSwap(old, current) {
						break
					}
				}

				time.Sleep(30 * time.Millisecond)
				active.Add(-1)

				return check.Result{Status: check.Pass}
			},
		}
	}

	Run(context.Background(), configured, 2, time.Second)

	if maximum.Load() > 2 {
		t.Errorf("maximum concurrent checks = %d, want at most 2", maximum.Load())
	}
}

func TestRunCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	configured := []config.ConfiguredCheck{
		{Check: &mockCheck{run: func(ctx context.Context) check.Result {
			return check.Result{Name: "cancelled", Status: check.Pass}
		}}},
	}

	results := Run(ctx, configured, 1, time.Second)

	if results[0].Status != check.Fail {
		t.Errorf("Status = %v, want Fail", results[0].Status)
	}
}

var _ = errors.Is
