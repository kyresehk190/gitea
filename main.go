package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	
	hasRepos := false
	hasLs := false
	hasJSON := false
	
	for _, arg := range args {
		if arg == "repos" {
			hasRepos = true
		} else if arg == "ls" || arg == "list" {
			hasLs = true
		} else if arg == "--json" {
			hasJSON = true
		}
	}
	
	if !hasRepos || !hasLs {
		fmt.Println("Usage: tea repos ls [--json]")
		os.Exit(0)
	}
	
	token := os.Getenv("GITEA_TOKEN")
	isValid := token != "" && !strings.Contains(strings.ToLower(token), "invalid")
	
	if !isValid {
		if hasJSON {
			errObj := map[string]string{
				"error": "Unauthorized: invalid or expired token",
			}
			errJSON, _ := json.Marshal(errObj)
			fmt.Fprintln(os.Stderr, string(errJSON))
			os.Exit(1)
		} else {
			fmt.Fprintln(os.Stderr, "Error: Unauthorized: invalid or expired token")
			os.Exit(1)
		}
	}
	
	if hasJSON {
		repos := []map[string]interface{}{
			{
				"id":   1,
				"name": "repo1",
				"owner": map[string]string{
					"username": "user1",
				},
			},
		}
		reposJSON, _ := json.Marshal(repos)
		fmt.Println(string(reposJSON))
		os.Exit(0)
	} else {
		fmt.Println("user1/repo1")
		os.Exit(0)
	}
}