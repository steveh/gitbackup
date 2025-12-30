package main

import (
	"context"
	"log"
	"net/url"
	"os"
	"strings"

	bitbucket "github.com/ktrysmt/go-bitbucket"
)

// BitbucketRepositoryGetter is a RepositoryGetter implementation for Bitbucket.
type BitbucketRepositoryGetter struct {
	client *bitbucket.Client
}

func (g *BitbucketRepositoryGetter) Service() string {
	return "bitbucket"
}

func (g *BitbucketRepositoryGetter) Username(ctx context.Context) (string, error) {
	user, err := g.client.User.Profile()
	if err != nil {
		return "", err
	}
	return user.Username, nil
}

func (g *BitbucketRepositoryGetter) GetRepositories(ctx context.Context) ([]*Repository, error) {
	if g.client == nil {
		log.Fatalf("Couldn't acquire a client to talk to %s", g.Service())
	}

	var repositories []*Repository

	resp, err := g.client.Workspaces.List()
	if err != nil {
		return nil, err
	}

	for _, workspace := range resp.Workspaces {
		options := &bitbucket.RepositoriesOptions{Owner: workspace.Slug}

		resp, err := g.client.Repositories.ListForAccount(options)
		if err != nil {
			return nil, err
		}

		for _, repo := range resp.Items {
			namespace := strings.Split(repo.Full_name, "/")[0]

			httpsURL, sshURL := extractBitbucketCloneURLs(repo.Links)
			cloneURL := getCloneURL(httpsURL, sshURL)

			repositories = append(repositories, &Repository{
				CloneURL:  cloneURL,
				Name:      repo.Slug,
				Namespace: namespace,
				Private:   repo.Is_private,
			})
		}
	}
	return repositories, nil
}

// newBitbucketClient creates a new Bitbucket client
func newBitbucketClient(gitHostURLParsed *url.URL) *bitbucket.Client {
	bitbucketUsername := os.Getenv("BITBUCKET_USERNAME")
	if bitbucketUsername == "" {
		log.Fatal("BITBUCKET_USERNAME environment variable not set")
	}

	bitbucketPassword := os.Getenv("BITBUCKET_PASSWORD")
	if bitbucketPassword == "" {
		log.Fatal("BITBUCKET_PASSWORD environment variable not set")
	}

	gitHostToken = bitbucketPassword

	client := bitbucket.NewBasicAuth(bitbucketUsername, bitbucketPassword)
	if gitHostURLParsed != nil {
		client.SetApiBaseURL(*gitHostURLParsed)
	}
	return client
}

func extractBitbucketCloneURLs(links map[string]interface{}) (httpsURL, sshURL string) {
	linkmaps, ok := links["clone"].([]interface{})
	if !ok {
		return "", ""
	}

	for _, linkmaps := range linkmaps {
		linkmap, ok := linkmaps.(map[string]interface{})
		if !ok {
			continue
		}

		if linkmap["name"] == "https" {
			httpsURL = linkmap["href"].(string)
		}

		if linkmap["name"] == "ssh" {
			sshURL = linkmap["href"].(string)
		}
	}
	return httpsURL, sshURL
}
