package cfn_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/cloudformation"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
	"thisguymartin/cfn-cleanup/internal/cfn"
)

// mockCFN implements CloudFormationAPI for testing.
type mockCFN struct {
	pages   []*cloudformation.ListStacksOutput
	pageIdx int
	listErr error

	describeOutput *cloudformation.DescribeStacksOutput
	describeErr    error
}

func (m *mockCFN) ListStacks(_ context.Context, _ *cloudformation.ListStacksInput, _ ...func(*cloudformation.Options)) (*cloudformation.ListStacksOutput, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	if m.pageIdx >= len(m.pages) {
		return &cloudformation.ListStacksOutput{}, nil
	}
	out := m.pages[m.pageIdx]
	m.pageIdx++
	return out, nil
}

func (m *mockCFN) DescribeStacks(_ context.Context, _ *cloudformation.DescribeStacksInput, _ ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error) {
	return m.describeOutput, m.describeErr
}

func (m *mockCFN) DeleteStack(_ context.Context, _ *cloudformation.DeleteStackInput, _ ...func(*cloudformation.Options)) (*cloudformation.DeleteStackOutput, error) {
	return &cloudformation.DeleteStackOutput{}, nil
}

func TestListAllStacks_SinglePage(t *testing.T) {
	now := time.Now()
	mock := &mockCFN{
		pages: []*cloudformation.ListStacksOutput{
			{
				StackSummaries: []types.StackSummary{
					makeSummary("stack-1", now),
					makeSummary("stack-2", now),
				},
			},
		},
	}

	stacks, err := cfn.ListAllStacks(context.Background(), mock)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stacks) != 2 {
		t.Errorf("expected 2 stacks, got %d", len(stacks))
	}
}

func TestListAllStacks_Pagination(t *testing.T) {
	now := time.Now()
	token := "page2"
	mock := &mockCFN{
		pages: []*cloudformation.ListStacksOutput{
			{
				StackSummaries: []types.StackSummary{
					makeSummary("stack-1", now),
				},
				NextToken: &token,
			},
			{
				StackSummaries: []types.StackSummary{
					makeSummary("stack-2", now),
					makeSummary("stack-3", now),
				},
			},
		},
	}

	stacks, err := cfn.ListAllStacks(context.Background(), mock)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stacks) != 3 {
		t.Errorf("expected 3 stacks across pages, got %d", len(stacks))
	}
}

func TestListAllStacks_Empty(t *testing.T) {
	mock := &mockCFN{
		pages: []*cloudformation.ListStacksOutput{
			{StackSummaries: []types.StackSummary{}},
		},
	}

	stacks, err := cfn.ListAllStacks(context.Background(), mock)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stacks) != 0 {
		t.Errorf("expected 0 stacks, got %d", len(stacks))
	}
}

func TestListAllStacks_ListError(t *testing.T) {
	listErr := errors.New("list failed")
	mock := &mockCFN{listErr: listErr}

	_, err := cfn.ListAllStacks(context.Background(), mock)
	if err == nil {
		t.Fatal("expected error from ListStacks, got nil")
	}
	if !errors.Is(err, listErr) && !strings.Contains(err.Error(), "list failed") {
		t.Errorf("error should wrap list failure: %v", err)
	}
}

func TestIsProtected_TagTrue(t *testing.T) {
	tagKey := cfn.DefaultProtectedTag
	tagVal := "true"
	mock := &mockCFN{
		describeOutput: &cloudformation.DescribeStacksOutput{
			Stacks: []types.Stack{
				{Tags: []types.Tag{{Key: &tagKey, Value: &tagVal}}},
			},
		},
	}

	protected, err := cfn.IsProtected(context.Background(), mock, "my-stack", cfn.DefaultProtectedTag)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !protected {
		t.Error("expected stack to be protected")
	}
}

func TestIsProtected_TagTrueCaseInsensitive(t *testing.T) {
	tagKey := cfn.DefaultProtectedTag
	tagVal := "TRUE"
	mock := &mockCFN{
		describeOutput: &cloudformation.DescribeStacksOutput{
			Stacks: []types.Stack{
				{Tags: []types.Tag{{Key: &tagKey, Value: &tagVal}}},
			},
		},
	}

	protected, err := cfn.IsProtected(context.Background(), mock, "my-stack", cfn.DefaultProtectedTag)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !protected {
		t.Error("expected stack with tag=TRUE (uppercase) to be protected")
	}
}

func TestIsProtected_NoTag(t *testing.T) {
	mock := &mockCFN{
		describeOutput: &cloudformation.DescribeStacksOutput{
			Stacks: []types.Stack{{Tags: []types.Tag{}}},
		},
	}

	protected, err := cfn.IsProtected(context.Background(), mock, "my-stack", cfn.DefaultProtectedTag)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if protected {
		t.Error("expected stack without tag to not be protected")
	}
}

func TestIsProtected_TagFalse(t *testing.T) {
	tagKey := cfn.DefaultProtectedTag
	tagVal := "false"
	mock := &mockCFN{
		describeOutput: &cloudformation.DescribeStacksOutput{
			Stacks: []types.Stack{
				{Tags: []types.Tag{{Key: &tagKey, Value: &tagVal}}},
			},
		},
	}

	protected, err := cfn.IsProtected(context.Background(), mock, "my-stack", cfn.DefaultProtectedTag)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if protected {
		t.Error("expected stack with tag=false to not be protected")
	}
}

func TestIsProtected_NoStacks(t *testing.T) {
	mock := &mockCFN{
		describeOutput: &cloudformation.DescribeStacksOutput{
			Stacks: []types.Stack{},
		},
	}

	protected, err := cfn.IsProtected(context.Background(), mock, "my-stack", cfn.DefaultProtectedTag)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if protected {
		t.Error("expected empty stacks response to return not protected")
	}
}

func TestIsProtected_DescribeError(t *testing.T) {
	mock := &mockCFN{
		describeErr: errors.New("api error"),
	}

	_, err := cfn.IsProtected(context.Background(), mock, "my-stack", cfn.DefaultProtectedTag)
	if err == nil {
		t.Error("expected error from describe, got nil")
	}
}

func TestIsProtected_TagValueNil(t *testing.T) {
	tagKey := cfn.DefaultProtectedTag
	mock := &mockCFN{
		describeOutput: &cloudformation.DescribeStacksOutput{
			Stacks: []types.Stack{
				{Tags: []types.Tag{{Key: &tagKey, Value: nil}}},
			},
		},
	}
	protected, err := cfn.IsProtected(context.Background(), mock, "my-stack", cfn.DefaultProtectedTag)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if protected {
		t.Error("tag with nil value should not protect")
	}
}

func TestIsProtected_OtherTagsOnly(t *testing.T) {
	otherKey := "Environment"
	otherVal := "dev"
	mock := &mockCFN{
		describeOutput: &cloudformation.DescribeStacksOutput{
			Stacks: []types.Stack{
				{Tags: []types.Tag{{Key: &otherKey, Value: &otherVal}}},
			},
		},
	}
	protected, err := cfn.IsProtected(context.Background(), mock, "my-stack", cfn.DefaultProtectedTag)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if protected {
		t.Error("stack without protection tag should not be protected")
	}
}

func TestIsProtected_ProtectionAmongOtherTags(t *testing.T) {
	protKey := cfn.DefaultProtectedTag
	protVal := "true"
	otherKey := "Env"
	otherVal := "staging"
	mock := &mockCFN{
		describeOutput: &cloudformation.DescribeStacksOutput{
			Stacks: []types.Stack{
				{Tags: []types.Tag{
					{Key: &otherKey, Value: &otherVal},
					{Key: &protKey, Value: &protVal},
				}},
			},
		},
	}
	protected, err := cfn.IsProtected(context.Background(), mock, "my-stack", cfn.DefaultProtectedTag)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !protected {
		t.Error("stack with protection tag among others should be protected")
	}
}

func TestIsProtected_CustomTagKey(t *testing.T) {
	customKey := "myapp:no-delete"
	customVal := "true"
	mock := &mockCFN{
		describeOutput: &cloudformation.DescribeStacksOutput{
			Stacks: []types.Stack{
				{Tags: []types.Tag{{Key: &customKey, Value: &customVal}}},
			},
		},
	}
	protected, err := cfn.IsProtected(context.Background(), mock, "my-stack", customKey)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !protected {
		t.Error("custom tag key with value true should protect")
	}
}
