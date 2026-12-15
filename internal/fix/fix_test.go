package fix

import (
	"context"
	"errors"
	"testing"

	"github.com/Inengs/vitals/internal/check"
	"github.com/Inengs/vitals/internal/config"
)

type mockFixer struct {
	called bool
	err    error
}

func (m *mockFixer) Run(context.Context) check.Result {
	return check.Result{Status: check.Fail}
}

func (m *mockFixer) Fix(context.Context) error {
	m.called = true
	return m.err
}

func TestApplySuccessfulFix(t *testing.T) {
	fixer := &mockFixer{}

	configured := []config.ConfiguredCheck{
		{Check: fixer},
	}

	results := []check.Result{
		{Name: "test", Status: check.Fail, Fixable: true},
	}

	err := Apply(context.Background(), configured, results, true)
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}

	if !fixer.called {
		t.Error("expected Fix() to be called")
	}
}

func TestApplyFixError(t *testing.T) {
	fixer := &mockFixer{
		err: errors.New("fix failed"),
	}

	configured := []config.ConfiguredCheck{
		{Check: fixer},
	}

	results := []check.Result{
		{Name: "test", Status: check.Fail, Fixable: true},
	}

	err := Apply(context.Background(), configured, results, true)
	if err == nil {
		t.Error("expected Apply() to return an error")
	}
}

func TestApplySkipsNonFixable(t *testing.T) {
	fixer := &mockFixer{}

	configured := []config.ConfiguredCheck{
		{Check: fixer},
	}

	results := []check.Result{
		{Name: "test", Status: check.Fail, Fixable: false},
	}

	err := Apply(context.Background(), configured, results, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if fixer.called {
		t.Error("Fix() should not have been called")
	}
}
