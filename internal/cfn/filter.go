package cfn

import (
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
)

// FilterByPrefix returns stacks with names starting with prefix.
func FilterByPrefix(stacks []types.StackSummary, prefix string) []types.StackSummary {
	var result []types.StackSummary
	for _, s := range stacks {
		if strings.HasPrefix(*s.StackName, prefix) {
			result = append(result, s)
		}
	}
	return result
}

// FilterByAge returns stacks older than maxAgeDays; 0 means no filter.
func FilterByAge(stacks []types.StackSummary, maxAgeDays int) []types.StackSummary {
	if maxAgeDays == 0 {
		return stacks
	}
	cutoff := time.Now().Add(-time.Duration(maxAgeDays) * 24 * time.Hour)
	var result []types.StackSummary
	for _, s := range stacks {
		if s.CreationTime != nil && s.CreationTime.Before(cutoff) {
			result = append(result, s)
		}
	}
	return result
}
