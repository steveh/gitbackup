package main

import (
	"context"
	"log"
	"time"
)

func handleGithubCreateUserMigration(c *appConfig) {
	getter, err := NewRepositoryGetterFromConfig(c)
	if err != nil {
		log.Fatalf("Error creating repository getter: %v", err)
	}
	if getter.Service() != "github" {
		log.Fatal("github.createUserMigration requires -service=github")
	}

	repos, err := getter.GetRepositories(context.Background())
	if err != nil {
		log.Fatalf("Error getting list of repositories: %v", err)
	}

	log.Printf("Creating a user migration for %d repos", len(repos))

	// Downcast to GitHub-specific getter to access the underlying client.
	ghGetter, ok := getter.(*GitHubRepositoryGetter)
	if !ok {
		log.Fatal("internal error: expected GitHubRepositoryGetter")
	}

	m, err := createGithubUserMigration(
		context.Background(),
		ghGetter.client, repos,
		c.githubCreateUserMigrationRetry,
		c.githubCreateUserMigrationRetryMax,
	)
	if err != nil {
		log.Fatalf("Error creating migration: %v", err)
	}

	if c.githubWaitForMigrationComplete {
		migrationStatePollingDuration := 60 * time.Second
		err = downloadGithubUserMigrationData(
			context.Background(),
			ghGetter.client, c.backupDir,
			m.ID,
			migrationStatePollingDuration,
		)
		if err != nil {
			log.Fatalf("Error querying/downloading migration: %v", err)
		}
	}

	orgs, err := getGithubUserOwnedOrgs(context.Background(), ghGetter.client)
	if err != nil {
		log.Fatal("Error getting user organizations", err)
	}
	for _, o := range orgs {
		orgRepos, err := getGithubOrgRepositories(context.Background(), ghGetter.client, o)
		if err != nil {
			log.Fatal("Error getting org repos", err)
		}
		if len(orgRepos) == 0 {
			log.Printf("No repos found in %s", *o.Login)
			continue
		}
		log.Printf("Creating a org migration (%s) for %d repos", *o.Login, len(orgRepos))
		oMigration, err := createGithubOrgMigration(context.Background(), ghGetter.client, *o.Login, orgRepos)
		if err != nil {
			log.Fatalf("Error creating migration: %v", err)
		}
		if c.githubWaitForMigrationComplete {
			migrationStatePollingDuration := 60 * time.Second
			downloadGithubOrgMigrationData(
				context.Background(),
				ghGetter.client,
				*o.Login,
				c.backupDir,
				oMigration.ID,
				migrationStatePollingDuration,
			)
		}
	}

}
