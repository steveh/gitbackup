package main

import (
	"context"
	"log"
	"strings"

	"github.com/google/go-github/v34/github"
)

// GitHubRepositoryGetter is a RepositoryGetter implementation for GitHub.
type GitHubRepositoryGetter struct {
	client             *github.Client
	repoType           string
	namespaceWhitelist []string
	ignoreFork         bool
}

func (g *GitHubRepositoryGetter) Service() string {
	return "github"
}

func (g *GitHubRepositoryGetter) Username(ctx context.Context) (string, error) {
	user, _, err := g.client.Users.Get(ctx, "")
	if err != nil {
		return "", err
	}
	if user.Login == nil {
		return "", nil
	}
	return *user.Login, nil
}

func (g *GitHubRepositoryGetter) GetRepositories(ctx context.Context) ([]*Repository, error) {
	if g.client == nil {
		log.Fatalf("Couldn't acquire a client to talk to %s", g.Service())
	}

	if g.repoType == "starred" {
		return getGithubStarredRepositories(ctx, g.client, g.ignoreFork)
	}

	var repositories []*Repository
	options := github.RepositoryListOptions{Type: g.repoType}

	for {
		repos, resp, err := g.client.Repositories.List(ctx, "", &options)
		if err != nil {
			return nil, err
		}
		for _, repo := range repos {
			if *repo.Fork && g.ignoreFork {
				continue
			}
			namespace := strings.Split(*repo.FullName, "/")[0]

			if len(g.namespaceWhitelist) > 0 && !contains(g.namespaceWhitelist, namespace) {
				continue
			}

			var httpsCloneURL, sshCloneURL string
			if repo.CloneURL != nil {
				httpsCloneURL = *repo.CloneURL
			}
			if repo.SSHURL != nil {
				sshCloneURL = *repo.SSHURL
			}

			cloneURL := getCloneURL(httpsCloneURL, sshCloneURL)
			repositories = append(repositories, &Repository{
				CloneURL:  cloneURL,
				Name:      *repo.Name,
				Namespace: namespace,
				Private:   *repo.Private,
			})
		}
		if resp.NextPage == 0 {
			break
		}
		options.ListOptions.Page = resp.NextPage
	}
	return repositories, nil
}

func getGithubStarredRepositories(ctx context.Context, client *github.Client, ignoreFork bool) ([]*Repository, error) {
	var repositories []*Repository
	options := github.ActivityListStarredOptions{}

	for {
		stars, resp, err := client.Activity.ListStarred(ctx, "", &options)
		if err != nil {
			return nil, err
		}
		for _, star := range stars {
			if *star.Repository.Fork && ignoreFork {
				continue
			}
			namespace := strings.Split(*star.Repository.FullName, "/")[0]

			var httpsCloneURL, sshCloneURL string
			if star.Repository.CloneURL != nil {
				httpsCloneURL = *star.Repository.CloneURL
			}
			if star.Repository.SSHURL != nil {
				sshCloneURL = *star.Repository.SSHURL
			}

			cloneURL := getCloneURL(httpsCloneURL, sshCloneURL)
			repositories = append(repositories, &Repository{
				CloneURL:  cloneURL,
				Name:      *star.Repository.Name,
				Namespace: namespace,
				Private:   *star.Repository.Private,
			})
		}
		if resp.NextPage == 0 {
			break
		}
		options.ListOptions.Page = resp.NextPage
	}
	return repositories, nil
}
