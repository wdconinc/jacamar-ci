package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/gitwebapis"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

const (
	githubAPI = "https://api.github.com"
)

var (
	client gitwebapis.Client
	// potentialKeys identifies a limited scope of environment variables.
	potentialKeys []string
)

type GitlabStatusPost struct {
	ID     string `json:"id,omitempty"`
	Name   string `json:"name,omitempty"`
	State  string `json:"state,omitempty"`
	SHA    string `json:"sha,omitempty" key:"CI_COMMIT_SHA" required:"true"`
	TarURL string `json:"target_url,omitempty" key:"CI_PIPELINE_URL" required:"true"`
}

// https://docs.gitlab.com/ee/api/commits.html#post-the-build-status-to-a-commit
func reportGitLabStatus(args arguments.ReportGitLabCmd, msg logging.Messenger) error {
	cleanURL, err := cleanTargetURL(args.TargetGitLabURL)
	if err != nil {
		return fmt.Errorf("invalid target URL provided: %w", err)
	}
	msg.Notify("Generating status report for GitLab")

	gsp := GitlabStatusPost{
		ID:    args.TargetProjectID,
		Name:  defaultJobName(args.TargetJobName),
		State: strings.ToLower(strings.TrimSpace(args.JobStatus)),
	}

	if !gitlabStatus()[gsp.State] {
		return fmt.Errorf("invalid job status encountered: %s", gsp.State)
	}
	if err = envparser.KeyVarMapping(&gsp, lookupUserVariables(potentialKeys)); err != nil {
		return err
	}

	resp, _ := json.Marshal(&gsp)
	apiURL := fmt.Sprintf("%s/api/v4/projects/%s/statuses/%s",
		cleanURL,
		gsp.ID,
		gsp.SHA,
	)
	msg.Stdout(fmt.Sprintf("API URL: %s", apiURL))

	err = client.PostBody(
		apiURL,
		map[string]string{
			"PRIVATE-TOKEN": args.APIToken,
			"CONTENT-TYPE":  "application/json",
		},
		bytes.NewReader(resp),
	)
	if err == nil {
		msg.Stdout("Status successfully reported.")
	}

	return err
}

type GitHubStatusPost struct {
	Context string `json:"context,omitempty"`
	State   string `json:"state,omitempty"`
	TarURL  string `json:"target_url,omitempty" key:"CI_PIPELINE_URL" required:"true"`
	SHA     string `json:"-" key:"CI_COMMIT_SHA" required:"true"`
}

// https://docs.github.com/en/rest/reference/repos#create-a-commit-status
func reportGitHubStatus(args arguments.ReportGitHubCmd, msg logging.Messenger) error {
	msg.Notify("Generating status report for GitHub")

	ghp := GitHubStatusPost{
		Context: defaultJobName(args.TargetJobName),
		State:   strings.ToLower(strings.TrimSpace(args.JobStatus)),
	}

	if !githubStatus()[ghp.State] {
		return fmt.Errorf("invalid job status encountered: %s", ghp.State)
	}
	if err := envparser.KeyVarMapping(&ghp, lookupUserVariables(potentialKeys)); err != nil {
		return err
	}

	resp, _ := json.Marshal(&ghp)
	apiURL := fmt.Sprintf("%s/repos/%s/%s/statuses/%s",
		githubAPI,
		strings.TrimSpace(args.TargetOwner),
		strings.TrimSpace(args.TargetProject),
		ghp.SHA,
	)
	msg.Stdout(fmt.Sprintf("API URL: %s", apiURL))

	err := client.PostBody(
		apiURL,
		map[string]string{
			"Authorization": "token " + args.APIToken,
			"Accept":        "application/vnd.github.v3+json",
		},
		bytes.NewReader(resp),
	)
	if err == nil {
		msg.Stdout("Status successfully reported.")
	}

	return err
}

func cleanTargetURL(tar string) (string, error) {
	u, err := url.Parse(tar)
	if err != nil {
		return "", err
	}

	if u.Scheme != "https" {
		return "", fmt.Errorf("insecure host URL (%s) detected", u.String())
	}

	u.Path = strings.TrimRightFunc(u.Path, func(r rune) bool {
		return r == '/'
	})

	return u.String(), nil
}

func lookupUserVariables(keys []string) map[string]string {
	userVars := make(map[string]string)

	for _, v := range keys {
		userVars[v] = os.Getenv(v)
	}

	return userVars
}

func defaultJobName(target string) string {
	if target != "" {
		return target
	}

	host, _ := os.Hostname()
	return host
}

func githubStatus() map[string]bool {
	return map[string]bool{
		"pending": true,
		"success": true,
		"error":   true,
		"failure": true,
	}
}

func gitlabStatus() map[string]bool {
	return map[string]bool{
		"pending":  true,
		"running":  true,
		"success":  true,
		"failed":   true,
		"canceled": true,
	}
}

func init() {
	client = gitwebapis.DefaultClient()

	potentialKeys = []string{
		"CI_COMMIT_SHA",
		"CI_PIPELINE_URL",
	}
}
