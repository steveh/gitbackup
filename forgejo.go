package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"

	forgejo "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
)

// ForgejoRepositoryGetter is a RepositoryGetter implementation for Forgejo.
type ForgejoRepositoryGetter struct {
	client   *forgejo.Client
	repoType string
}

func (g *ForgejoRepositoryGetter) Service() string {
	return "forgejo"
}

func (g *ForgejoRepositoryGetter) Username(ctx context.Context) (string, error) {
	user, _, err := g.client.GetMyUserInfo()
	if err != nil {
		return "", err
	}
	return user.UserName, nil
}

func (g *ForgejoRepositoryGetter) GetRepositories(ctx context.Context) ([]*Repository, error) {
	if g.client == nil {
		log.Fatalf("Couldn't acquire a client to talk to %s", g.Service())
	}

	switch g.repoType {
	case "starred":
		user, _, err := g.client.GetMyUserInfo()
		if err != nil {
			log.Fatalf("Error fetching user info from %s: %v", g.Service(), err)
		}

		log.Printf("Found user %s with ID %d", user.UserName, user.ID)

		repos, err := paginateForgejoRepositories(func(page int) ([]*forgejo.Repository, *forgejo.Response, error) {
			return g.client.SearchRepos(forgejo.SearchRepoOptions{
				ListOptions:     forgejo.ListOptions{Page: page},
				StarredByUserID: user.ID,
			})
		})
		if err != nil {
			return nil, fmt.Errorf("fetching starred repositories: %v", err)
		}

		return repos, nil
	case "user", "":
		repos, err := paginateForgejoRepositories(func(page int) ([]*forgejo.Repository, *forgejo.Response, error) {
			return g.client.ListMyRepos(forgejo.ListReposOptions{
				ListOptions: forgejo.ListOptions{Page: page},
			})
		})
		if err != nil {
			return nil, fmt.Errorf("fetching user repositories: %v", err)
		}

		return repos, nil
	default:
		return nil, fmt.Errorf("unknown repo type: %s", g.repoType)
	}
}

// newForgejoClient creates a new Forgejo client.
func newForgejoClient(gitHostURLParsed *url.URL) *forgejo.Client {
	forgejoToken := os.Getenv("FORGEJO_TOKEN")
	if forgejoToken == "" {
		log.Fatal("FORGEJO_TOKEN environment variable not set")
	}

	url := "https://" + knownServices["forgejo"]
	if gitHostURLParsed != nil {
		url = gitHostURLParsed.String()
	}

	client, err := forgejo.NewClient(url, forgejo.SetToken(forgejoToken), forgejo.SetForgejoVersion(""))
	if err != nil {
		log.Fatalf("Error creating forgejo client: %v", err)
	}

	return client
}

func paginateForgejoRepositories(fetch func(page int) ([]*forgejo.Repository, *forgejo.Response, error)) ([]*Repository, error) {
	var repositories []*Repository
	page := 1

	for {
		results, resp, err := fetch(page)
		if err != nil {
			return nil, err
		}

		for _, repo := range results {
			repositories = append(repositories, &Repository{
				CloneURL:  repo.CloneURL,
				Name:      repo.Name,
				Namespace: repo.Owner.UserName,
				Private:   repo.Private,
			})
		}

		if resp == nil || resp.NextPage == 0 {
			break
		}

		page = resp.NextPage
	}

	return repositories, nil
}
