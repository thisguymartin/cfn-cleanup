package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation"
	logger "github.com/charmbracelet/log"

	"thisguymartin/cfn-cleanup/internal/cfn"
)

func main() {
	prefix := flag.String("prefix", "thisguymartin-pit", "Stack name prefix to match (min 2 chars)")
	region := flag.String("region", "", "AWS region (defaults to AWS_REGION env var or ~/.aws/config)")
	profile := flag.String("profile", "", "AWS named profile to use")
	deleteFlag := flag.Bool("delete", false, "Delete matching stacks")
	dryRun := flag.Bool("dry-run", false, "Preview what would be deleted (checks protection tags, no changes made)")
	force := flag.Bool("force", false, "Skip confirmation prompt when deleting (useful for CI)")
	maxAge := flag.Int("max-age", 0, "Only target stacks older than N days (0 = no age filter)")
	concurrency := flag.Int("concurrency", 1, "Number of stacks to delete in parallel")

	flag.Parse()

	// Guard: minimum prefix length to prevent mass-deletion accidents.
	if len(*prefix) < cfn.MinPrefixLength {
		logger.Fatal("prefix must be at least 2 characters to prevent accidental mass deletion", "prefix", *prefix)
	}

	cfgOpts := []func(*config.LoadOptions) error{
		config.WithRegion(*region),
	}
	if *profile != "" {
		cfgOpts = append(cfgOpts, config.WithSharedConfigProfile(*profile))
	}

	awsCfg, err := config.LoadDefaultConfig(context.TODO(), cfgOpts...)
	if err != nil {
		logger.Fatal("unable to load AWS SDK config", "error", err)
	}

	client := cloudformation.NewFromConfig(awsCfg)
	ctx := context.Background()

	// Fetch all active stacks (handles pagination automatically).
	allStacks, err := cfn.ListAllStacks(ctx, client)
	if err != nil {
		logger.Fatal("failed to list stacks", "error", err)
	}

	// Apply filters.
	stacks := cfn.FilterByPrefix(allStacks, *prefix)
	if *maxAge > 0 {
		stacks = cfn.FilterByAge(stacks, *maxAge)
	}

	if len(stacks) == 0 {
		logger.Info("No matching stacks found", "prefix", *prefix)
		return
	}

	// Display matching stacks.
	fmt.Println()
	for _, stack := range stacks {
		logger.Info("Found stack",
			"name", *stack.StackName,
			"status", stack.StackStatus,
			"created", stack.CreationTime,
		)
	}
	fmt.Printf("\n%d stack(s) match prefix %q\n\n", len(stacks), *prefix)

	// Always preview what will happen — check protection tags for every matched stack.
	// This runs whether the user passed --dry-run or --delete.
	fmt.Println("Previewing changes...")
	var toDelete []string
	wouldSkip := 0
	for _, stack := range stacks {
		protected, err := cfn.IsProtected(ctx, client, *stack.StackName, cfn.DefaultProtectedTag)
		if err != nil {
			logger.Warn("Could not check protection tag, will skip", "stack", *stack.StackName, "error", err)
			wouldSkip++
			continue
		}
		if protected {
			logger.Warn("Skip (protected)", "stack", *stack.StackName)
			wouldSkip++
		} else {
			logger.Info("Would delete", "stack", *stack.StackName)
			toDelete = append(toDelete, *stack.StackName)
		}
	}
	fmt.Printf("\n%d would be deleted, %d would be skipped (protected)\n\n", len(toDelete), wouldSkip)

	if *dryRun || !*deleteFlag {
		if !*deleteFlag {
			logger.Info("Run with -delete to delete, or -dry-run to preview without deleting.")
		}
		return
	}

	if len(toDelete) == 0 {
		logger.Info("Nothing to delete")
		return
	}

	// Confirmation prompt (skipped with --force).
	if !*force {
		fmt.Printf("Confirm deletion of %d stack(s) with prefix %q? (y/N): ", len(toDelete), *prefix)
		var confirm string
		fmt.Scanln(&confirm)
		if strings.ToLower(confirm) != "y" {
			logger.Info("Deletion cancelled")
			return
		}
	}

	// Delete confirmed stacks concurrently.
	conc := *concurrency
	if conc < 1 {
		conc = 1
	}

	sem := make(chan struct{}, conc)
	var wg sync.WaitGroup
	var mu sync.Mutex
	failed := 0

	for _, stackName := range toDelete {
		stackName := stackName
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			logger.Info("Deleting", "stack", stackName)
			if err := cfn.DeleteAndWait(ctx, client, stackName); err != nil {
				logger.Error("Failed to delete", "stack", stackName, "error", err)
				mu.Lock()
				failed++
				mu.Unlock()
				return
			}
			logger.Info("Deleted", "stack", stackName)
		}()
	}
	wg.Wait()

	if failed > 0 {
		logger.Error(fmt.Sprintf("%d stack(s) failed to delete", failed))
		os.Exit(1)
	}

	logger.Info("Done")
}
