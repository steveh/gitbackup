package main

import (
	"context"
	"log"
	"strings"

	gitlab "github.com/xanzy/go-gitlab"
)

// GitLabRepositoryGetter is a RepositoryGetter implementation for GitLab.
type GitLabRepositoryGetter struct {
	client         *gitlab.Client
	visibility     string
	membershipType string
	ignoreFork     bool
}

func (g *GitLabRepositoryGetter) Service() string {
	return "gitlab"
}

func (g *GitLabRepositoryGetter) Username(ctx context.Context) (string, error) {
	user, _, err := g.client.Users.CurrentUser()
	if err != nil {
		return "", err
	}
	return user.Username, nil
}

func (g *GitLabRepositoryGetter) GetRepositories(ctx context.Context) ([]*Repository, error) {
	if g.client == nil {
		log.Fatalf("Couldn't acquire a client to talk to %s", g.Service())
	}

	var repositories []*Repository
	var visibility gitlab.VisibilityValue
	var boolTrue bool = true

	gitlabListOptions := gitlab.ListProjectsOptions{}

	switch g.membershipType {
	case "owner":
		gitlabListOptions.Owned = &boolTrue
	case "member":
		gitlabListOptions.Membership = &boolTrue
	case "starred":
		gitlabListOptions.Starred = &boolTrue
	case "all":
		gitlabListOptions.Owned = &boolTrue
		gitlabListOptions.Membership = &boolTrue
		gitlabListOptions.Starred = &boolTrue
	}

	if g.visibility != "all" {
		switch g.visibility {
		case "public":
			visibility = gitlab.PublicVisibility
		case "private":
			visibility = gitlab.PrivateVisibility
		case "internal":
			fallthrough
		case "default":
			visibility = gitlab.InternalVisibility
		}
		gitlabListOptions.Visibility = &visibility
	}

	for {
		repos, resp, err := g.client.Projects.ListProjects(&gitlabListOptions)
		if err != nil {
			return nil, err
		}
		for _, repo := range repos {
			namespace := strings.Split(repo.PathWithNamespace, "/")[0]
			cloneURL := getCloneURL(repo.WebURL, repo.SSHURLToRepo)
			repositories = append(repositories, &Repository{
				CloneURL:  cloneURL,
				Name:      repo.Name,
				Namespace: namespace,
				Private:   repo.Visibility == "private",
			})
		}
		if resp.NextPage == 0 {
			break
		}
		gitlabListOptions.ListOptions.Page = resp.NextPage
	}
	return repositories, nil
}
