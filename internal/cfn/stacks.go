package cfn

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/cloudformation"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
)

// CloudFormationAPI is the CloudFormation surface used by this package.
type CloudFormationAPI interface {
	ListStacks(ctx context.Context, params *cloudformation.ListStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.ListStacksOutput, error)
	DescribeStacks(ctx context.Context, params *cloudformation.DescribeStacksInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DescribeStacksOutput, error)
	DeleteStack(ctx context.Context, params *cloudformation.DeleteStackInput, optFns ...func(*cloudformation.Options)) (*cloudformation.DeleteStackOutput, error)
}

// DefaultProtectedTag: set value "true" to skip deletion.
const DefaultProtectedTag = "cfn-cleanup:protected"

// MinPrefixLength is the minimum prefix length (safety guard).
const MinPrefixLength = 2

var activeStatuses = []types.StackStatus{
	types.StackStatusCreateComplete,
	types.StackStatusCreateInProgress,
	types.StackStatusRollbackComplete,
	types.StackStatusRollbackFailed,
	types.StackStatusUpdateRollbackFailed,
	types.StackStatusUpdateComplete,
	types.StackStatusImportRollbackComplete,
}

// ListAllStacks returns all active stacks (paginated).
func ListAllStacks(ctx context.Context, client CloudFormationAPI) ([]types.StackSummary, error) {
	var all []types.StackSummary
	var nextToken *string

	for {
		out, err := client.ListStacks(ctx, &cloudformation.ListStacksInput{
			NextToken:         nextToken,
			StackStatusFilter: activeStatuses,
		})
		if err != nil {
			return nil, fmt.Errorf("list stacks: %w", err)
		}
		all = append(all, out.StackSummaries...)
		if out.NextToken == nil {
			break
		}
		nextToken = out.NextToken
	}
	return all, nil
}

// IsProtected reports whether the stack has the given tag set to "true".
func IsProtected(ctx context.Context, client CloudFormationAPI, stackName, tagKey string) (bool, error) {
	out, err := client.DescribeStacks(ctx, &cloudformation.DescribeStacksInput{
		StackName: &stackName,
	})
	if err != nil {
		return false, err
	}
	if len(out.Stacks) == 0 {
		return false, nil
	}
	for _, tag := range out.Stacks[0].Tags {
		if tag.Key != nil && *tag.Key == tagKey {
			return tag.Value != nil && strings.ToLower(*tag.Value) == "true", nil
		}
	}
	return false, nil
}

// DeleteAndWait deletes a stack and waits up to 30 min for completion.
func DeleteAndWait(ctx context.Context, client *cloudformation.Client, stackName string) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()

	_, err := client.DeleteStack(ctx, &cloudformation.DeleteStackInput{
		StackName: &stackName,
	})
	if err != nil {
		return fmt.Errorf("delete stack %s: %w", stackName, err)
	}

	waiter := cloudformation.NewStackDeleteCompleteWaiter(client, func(o *cloudformation.StackDeleteCompleteWaiterOptions) {
		o.MinDelay = 15 * time.Second
		o.MaxDelay = 30 * time.Second
	})

	err = waiter.Wait(ctx, &cloudformation.DescribeStacksInput{
		StackName: &stackName,
	}, 30*time.Minute)

	if err != nil {
		checkCtx, checkCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer checkCancel()
		_, descErr := client.DescribeStacks(checkCtx, &cloudformation.DescribeStacksInput{
			StackName: &stackName,
		})
		if descErr != nil && strings.Contains(descErr.Error(), "does not exist") {
			return nil
		}
		return fmt.Errorf("wait for deletion of %s: %w", stackName, err)
	}
	return nil
}
