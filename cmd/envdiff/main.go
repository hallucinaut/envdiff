package main

import (
	"os/signal"
	"syscall"
	"context"
	"os/signal"
	"syscall"
	"context"
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/fatih/color"
)

type EnvDiff struct {
	Left      map[string]string
	Right     map[string]string
	Common    map[string]string
	OnlyIn    map[string]map[string]string
	LeftOnly  map[string]string
	RightOnly map[string]string
}

func main() {
	if len(os.Args) < 3 {
		printUsage()
		os.Exit(1)
	}

	leftFile := os.Args[1]
	rightFile := os.Args[2]

	left, right, err := loadEnvFiles(leftFile, rightFile)
	if err != nil {
		color.Red("Error: %v", err)
		os.Exit(1)
	}

	diff := calculateDiff(left, right)

	fmt.Println(color.CyanString("\n=== ENVIRONMENT DIFF REPORT ===\n"))

	printCommon(diff.Common, len(diff.Common))
	printOnlyIn(diff.LeftOnly, "left")
	printOnlyIn(diff.RightOnly, "right")

	fmt.Println(color.YellowString("\n\n=== SYNC SCRIPT ==="))
	printSyncScript(diff)
}

func loadEnvFiles(leftFile, rightFile string) (map[string]string, map[string]string, error) {
	left, err := parseEnvFile(leftFile)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse %s: %v", leftFile, err)
	}

	right, err := parseEnvFile(rightFile)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse %s: %v", rightFile, err)
	}

	return left, right, nil
}

func parseEnvFile(filename string) (map[string]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	env := make(map[string]string)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			env[key] = value
		}
	}

	return env, scanner.Err()
}

func calculateDiff(left, right map[string]string) EnvDiff {
	diff := EnvDiff{
		Common:    make(map[string]string),
		LeftOnly:  make(map[string]string),
		RightOnly: make(map[string]string),
	}

	leftKeys := make(map[string]bool)
	rightKeys := make(map[string]bool)

	for key := range left {
		leftKeys[key] = true
	}

	for key := range right {
		rightKeys[key] = true
	}

	for key := range leftKeys {
		if rightKeys[key] {
			if left[key] == right[key] {
				diff.Common[key] = left[key]
			} else {
				diff.LeftOnly[key] = left[key]
				diff.RightOnly[key] = right[key]
			}
		} else {
			diff.LeftOnly[key] = left[key]
		}
	}

	for key := range rightKeys {
		if !leftKeys[key] {
			diff.RightOnly[key] = right[key]
		}
	}

	return diff
}

func printCommon(env map[string]string, count int) {
	if count == 0 {
		return
	}

	color.Green("\nCommon variables (%d):", count)
	fmt.Println(strings.Repeat("=", 50))

	keys := sortedKeys(env)
	for _, key := range keys {
		fmt.Printf("  %s=%s\n", color.HiWhiteString(key), truncateValue(env[key], 40))
	}
}

func printOnlyIn(env map[string]string, source string) {
	if len(env) == 0 {
		return
	}

	color.Yellow("\nOnly in %s (%d):", source, len(env))
	fmt.Println(strings.Repeat("-", 50))

	keys := sortedKeys(env)
	for _, key := range keys {
		fmt.Printf("  %s %s\n", color.HiRedString(source), color.HiYellowString(key))
		fmt.Printf("    %s=%s\n", color.HiWhiteString("value:"), truncateValue(env[key], 50))
	}
}

func printSyncScript(diff EnvDiff) {
	fmt.Println("\nSync from left to right:")
	fmt.Println("----------------------------")
	
	for _, key := range sortedKeys(diff.LeftOnly) {
		fmt.Printf("  export %s=%q\n", key, diff.LeftOnly[key])
	}

	if len(diff.RightOnly) > 0 {
		fmt.Println("\nSync modified values:")
		fmt.Println("----------------------------")
		for _, key := range sortedKeys(diff.RightOnly) {
			fmt.Printf("  export %s=%q  # Changed\n", key, diff.RightOnly[key])
		}
	}
}

func sortedKeys(env map[string]string) []string {
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func truncateValue(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max-3] + "..."
}

func printUsage() {
	fmt.Println(color.CyanString("envdiff - Environment Variable Diff & Sync Tool"))
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  envdiff <left_file> <right_file> [--json]")
	fmt.Println()
	fmt.Println("Arguments:")
	fmt.Println("  left_file    Path to first environment file")
	fmt.Println("  right_file   Path to second environment file")
	fmt.Println("  --json       Output in JSON format")
	fmt.Println()
	fmt.Println("Example:")
	fmt.Println("  envdiff .env.dev .env.prod")
	fmt.Println()
}