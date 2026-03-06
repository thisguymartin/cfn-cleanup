package cfn_test

import (
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
	"thisguymartin/cfn-cleanup/internal/cfn"
)

func strPtr(s string) *string { return &s }
func timePtr(t time.Time) *time.Time { return &t }

func makeSummary(name string, createdAt time.Time) types.StackSummary {
	return types.StackSummary{
		StackName:    strPtr(name),
		CreationTime: timePtr(createdAt),
	}
}

func TestFilterByPrefix(t *testing.T) {
	now := time.Now()
	stacks := []types.StackSummary{
		makeSummary("dev-app-1", now),
		makeSummary("dev-app-2", now),
		makeSummary("prod-app-1", now),
		makeSummary("staging-app", now),
	}

	tests := []struct {
		prefix    string
		wantCount int
	}{
		{"dev-", 2},
		{"prod-", 1},
		{"staging-", 1},
		{"nothing-", 0},
		{"dev", 2},
		{"", 4},
	}

	for _, tt := range tests {
		got := cfn.FilterByPrefix(stacks, tt.prefix)
		if len(got) != tt.wantCount {
			t.Errorf("FilterByPrefix(%q) returned %d stacks, want %d", tt.prefix, len(got), tt.wantCount)
		}
	}
}

func TestFilterByPrefix_Empty(t *testing.T) {
	got := cfn.FilterByPrefix(nil, "dev-")
	if len(got) != 0 {
		t.Errorf("expected empty result for nil input, got %d", len(got))
	}
}

func TestFilterByAge(t *testing.T) {
	now := time.Now()
	stacks := []types.StackSummary{
		makeSummary("old-stack", now.Add(-10*24*time.Hour)),    // 10 days old
		makeSummary("new-stack", now.Add(-1*24*time.Hour)),     // 1 day old
		makeSummary("ancient-stack", now.Add(-30*24*time.Hour)), // 30 days old
	}

	tests := []struct {
		name       string
		maxAgeDays int
		wantCount  int
	}{
		{"no filter", 0, 3},
		{"5 days", 5, 2},
		{"15 days", 15, 1},
		{"31 days", 31, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cfn.FilterByAge(stacks, tt.maxAgeDays)
			if len(got) != tt.wantCount {
				t.Errorf("FilterByAge(%d) = %d stacks, want %d", tt.maxAgeDays, len(got), tt.wantCount)
			}
		})
	}
}

func TestFilterByAge_NilCreationTime(t *testing.T) {
	stacks := []types.StackSummary{
		{StackName: strPtr("no-time"), CreationTime: nil},
	}
	got := cfn.FilterByAge(stacks, 5)
	if len(got) != 0 {
		t.Errorf("expected stack with nil CreationTime to be excluded, got %d", len(got))
	}
}
