package main

import (
	"context"
	"log"
	"net/url"
	"os"
	"strings"

	"github.com/google/go-github/v34/github"
	"golang.org/x/oauth2"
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

// newGitHubClient creates a new GitHub client
func newGitHubClient(gitHostURLParsed *url.URL) *github.Client {
	githubToken := getOrCreateGitHubToken()
	gitHostToken = githubToken

	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: githubToken},
	)
	tc := oauth2.NewClient(context.Background(), ts)
	client := github.NewClient(tc)

	if gitHostURLParsed != nil {
		client.BaseURL = gitHostURLParsed
	}
	return client
}

// getOrCreateGitHubToken retrieves or creates a GitHub token
func getOrCreateGitHubToken() string {
	githubToken := os.Getenv("GITHUB_TOKEN")
	if githubToken != "" {
		return githubToken
	}

	githubToken, err := getToken("GITHUB")
	if err != nil {
		githubToken = startOAuthFlow()
	}

	if githubToken == "" {
		log.Fatal("GitHub token not available")
	}

	err = saveToken("GITHUB", githubToken)
	if err != nil {
		log.Fatal("Error saving token")
	}

	return githubToken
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
