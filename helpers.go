package main

// validGitlabProjectMembership checks if the given membership type is valid
func validGitlabProjectMembership(membership string) bool {
	validMemberships := []string{"all", "owner", "member", "starred"}
	for _, m := range validMemberships {
		if membership == m {
			return true
		}
	}
	return false
}

// contains checks if a string exists in a slice of strings
func contains(list []string, x string) bool {
	for _, item := range list {
		if item == x {
			return true
		}
	}
	return false
}

// getCloneURL returns the appropriate clone URL based on the useHTTPSClone setting
func getCloneURL(httpsURL, sshURL string) string {
	if useHTTPSClone != nil && *useHTTPSClone {
		return httpsURL
	}
	return sshURL
}
