package main

import (
	"fmt"
	"log"
	"net/http"
	"net/url"

	"github.com/99designs/keyring"
	"github.com/cli/oauth/device"
)

var keyringServiceName = "gitbackup-cli"
var gitbackupClientID = "7b56a77c7dfba0800524"

func startOAuthFlow() string {
	clientID := gitbackupClientID
	scopes := []string{"repo", "user", "admin:org"}
	httpClient := http.DefaultClient

	code, err := device.RequestCode(httpClient, "https://github.com/login/device/code", clientID, scopes)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Copy code: %s\n", code.UserCode)
	fmt.Printf("then open: %s\n", code.VerificationURI)

	accessToken, err := device.PollToken(httpClient, "https://github.com/login/oauth/access_token", clientID, code)
	if err != nil {
		panic(err)
	}

	return accessToken.Token
}

func saveToken(service string, token string) error {
	ring, err := keyring.Open(keyring.Config{
		ServiceName: keyringServiceName,
	})
	if err != nil {
		return err
	}

	err = ring.Set(keyring.Item{
		Key:  service + "_TOKEN",
		Data: []byte(token),
	})
	return err
}

func getToken(service string) (string, error) {
	ring, err := keyring.Open(keyring.Config{
		ServiceName: keyringServiceName,
	})
	if err != nil {
		return "", err
	}
	i, err := ring.Get(service + "_TOKEN")
	if err != nil {
		return "", err
	}
	return string(i.Data), nil
}

func newClient(service string, gitHostURL string) interface{} {
	gitHostURLParsed := parseGitHostURL(gitHostURL)

	switch service {
	case "github":
		return newGitHubClient(gitHostURLParsed)
	case "gitlab":
		return newGitLabClient(gitHostURLParsed)
	case "bitbucket":
		return newBitbucketClient(gitHostURLParsed)
	case "forgejo":
		return newForgejoClient(gitHostURLParsed)
	default:
		return nil
	}
}

// parseGitHostURL parses the git host URL if provided
func parseGitHostURL(gitHostURL string) *url.URL {
	if len(gitHostURL) == 0 {
		return nil
	}

	gitHostURLParsed, err := url.Parse(gitHostURL)
	if err != nil {
		log.Fatalf("Invalid git host URL: %s", gitHostURL)
	}
	api, _ := url.Parse("api/v4/")
	return gitHostURLParsed.ResolveReference(api)
}
