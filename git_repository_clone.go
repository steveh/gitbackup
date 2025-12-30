package main

import (
	"context"
	"fmt"
	"log"
	"sync"
)

// handleGitRepositoryClone clones or updates all repositories for the configured service
func handleGitRepositoryClone(c *appConfig) error {

	// Used for waiting for all the goroutines to finish before exiting
	var wg sync.WaitGroup
	defer wg.Wait()

	// Set global variables used by helper functions
	useHTTPSClone = &c.useHTTPSClone
	ignorePrivate = &c.ignorePrivate

	getter, err := NewRepositoryGetterFromConfig(c)
	if err != nil {
		return err
	}

	ctx := context.Background()
	tokens := make(chan bool, MaxConcurrentClones)
	gitHostUsername, err = getter.Username(ctx)
	if err != nil {
		return err
	}

	if len(gitHostUsername) == 0 && c.ignorePrivate && c.useHTTPSClone {
		return fmt.Errorf("your Git host's username is needed for backing up private repositories via HTTPS")
	}

	repositories, err := getter.GetRepositories(ctx)
	if err != nil {
		return err
	}
	if len(repositories) == 0 {
		return fmt.Errorf("no repositories retrieved")
	}

	log.Printf("Backing up %v repositories now..\n", len(repositories))
	for _, repo := range repositories {
		tokens <- true
		wg.Add(1)
		go func(repo *Repository) {
			stdoutStderr, err := backUp(c.backupDir, repo, c.bare, &wg)
			if err != nil {
				log.Printf("Error backing up %s: %s\n", repo.Name, stdoutStderr)
			}
			<-tokens
		}(repo)
	}
	return nil
}
