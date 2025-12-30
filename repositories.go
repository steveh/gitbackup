package main

import (
	"context"
	"fmt"
	"net/http"
)

// Response is derived from the following sources:
// https://github.com/google/go-github/blob/27c7c32b6d369610435bd2ad7b4d8554f235eb01/github/github.go#L301
// https://github.com/xanzy/go-gitlab/blob/3acf8d75e9de17ad4b41839a7cabbf2537760ab4/gitlab.go#L286
type Response struct {
	*http.Response

	// These fields provide the page values for paginating through a set of
	// results. Any or all of these may be set to the zero value for
	// responses that are not part of a paginated set, or for which there
	// are no additional pages.

	NextPage  int
	PrevPage  int
	FirstPage int
	LastPage  int
}

// Repository represents a git repository to be backed up
type Repository struct {
	CloneURL  string
	Name      string
	Namespace string
	Private   bool
}

// RepositoryGetter defines an abstraction for fetching repositories
// from a particular git hosting service.
type RepositoryGetter interface {
	// Service returns the service identifier (e.g. "github").
	Service() string

	// Username returns the username associated with the authenticated client.
	// Implementations may return an empty string if not applicable.
	Username(ctx context.Context) (string, error)

	// GetRepositories returns all repositories that match the current
	// configuration for this getter.
	GetRepositories(ctx context.Context) ([]*Repository, error)
}

// NewRepositoryGetterFromConfig constructs a RepositoryGetter based on the
// provided application configuration. It is responsible for choosing the
// strategy, constructing the correct client, and wiring relevant options.
func NewRepositoryGetterFromConfig(c *appConfig) (RepositoryGetter, error) {
	gitHostURLParsed := parseGitHostURL(c.gitHostURL)

	switch c.service {
	case "github":
		client := newGitHubClient(gitHostURLParsed)
		return &GitHubRepositoryGetter{
			client:             client,
			repoType:           c.githubRepoType,
			namespaceWhitelist: c.githubNamespaceWhitelist,
			ignoreFork:         c.ignoreFork,
		}, nil
	case "gitlab":
		client := newGitLabClient(gitHostURLParsed)
		return &GitLabRepositoryGetter{
			client:         client,
			visibility:     c.gitlabProjectVisibility,
			membershipType: c.gitlabProjectMembershipType,
			ignoreFork:     c.ignoreFork,
		}, nil
	case "bitbucket":
		client := newBitbucketClient(gitHostURLParsed)
		return &BitbucketRepositoryGetter{
			client: client,
		}, nil
	case "forgejo":
		client := newForgejoClient(gitHostURLParsed)
		return &ForgejoRepositoryGetter{
			client:   client,
			repoType: c.forgejoRepoType,
		}, nil
	default:
		return nil, fmt.Errorf("unsupported service %q", c.service)
	}
}
