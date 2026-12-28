// PROVIDED: prints one number from policy.json, for the shell scripts.
// Usage: go run ./cmd/policy rpo_hours|rto_minutes|retention_count
package main

import (
	"fmt"
	"os"

	"onprem_release/internal/policy"
)

func main() {
	path := os.Getenv("POLICY_FILE")
	if path == "" {
		path = "policy.json"
	}
	p, err := policy.Load(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: policy rpo_hours|rto_minutes|retention_count")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "rpo_hours":
		fmt.Println(p.Backup.RPOHours)
	case "rto_minutes":
		fmt.Println(p.Backup.RTOMinutes)
	case "retention_count":
		fmt.Println(p.Backup.RetentionCount)
	default:
		fmt.Fprintln(os.Stderr, "unknown key:", os.Args[1])
		os.Exit(2)
	}
}
