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
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/gitwebapis"
)

const (
	gitlabTokenKey = "BUILDSTATUS_TOKEN_GITLAB"
)

var (
	client       gitwebapis.Client
	gitlabKeys   []string
	gitlabStatus map[string]bool
)

type GitlabStatusPost struct {
	ID     string `json:"id,omitempty"`
	Name   string `json:"name,omitempty"`
	State  string `json:"state,omitempty" key:"CI_JOB_NAME" required:"true"`
	SHA    string `json:"sha,omitempty" key:"CI_COMMIT_SHA" required:"true"`
	TarURL string `json:"target_url,omitempty" key:"CI_PIPELINE_URL" required:"true"`
}

// https://docs.gitlab.com/ee/api/commits.html#post-the-build-status-to-a-commit
func reportGitLabStatus(args arguments.ReportGitLabCmd, msg logging.Messenger) error {
	cleanURL, err := cleanTargetURL(args.TargetGitLabURL)
	if err != nil {
		return fmt.Errorf("invalid target URL provided: %w", err)
	}
	msg.Notify(fmt.Sprintf("Generating status report for GitLab (%s)", cleanURL))

	gsp := GitlabStatusPost{
		ID:   args.TargetProjectID,
		Name: defaultJobName(args.TargetJobName),
	}

	if err = envparser.KeyVarMapping(&gsp, lookupUserVariables(gitlabKeys)); err != nil {
		return err
	}
	if args.JobStatus != "" {
		gsp.State = strings.TrimSpace(args.JobStatus)
	}

	if !gitlabStatus[gsp.State] {
		return fmt.Errorf("invalid job status encountered: %s", gsp.State)
	}

	resp, _ := json.Marshal(&gsp)
	apiURL := fmt.Sprintf("%s/api/v4/projects/%s/statuses/%s",
		cleanURL,
		gsp.ID,
		gsp.SHA,
	)

	err = client.PostBody(apiURL, map[string]string{
		"PRIVATE-TOKEN": os.Getenv(gitlabTokenKey),
		"CONTENT-TYPE":  "application/json",
	}, bytes.NewReader(resp))

	if err != nil {
		return err
	}

	msg.Stdout("Status successfully reported.")
	return nil
}

func defaultJobName(target string) string {
	if target != "" {
		return target
	}

	host, _ := os.Hostname()
	return host
}

func lookupUserVariables(keys []string) map[string]string {
	userVars := make(map[string]string)

	for _, v := range keys {
		userVars[v] = os.Getenv(v)
	}

	return userVars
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

func init() {
	client = gitwebapis.DefaultClient()

	gitlabKeys = []string{
		"CI_COMMIT_SHA",
		"CI_JOB_NAME",
		"CI_PIPELINE_URL",
	}
	gitlabStatus = map[string]bool{
		"pending":  true,
		"running":  true,
		"success":  true,
		"failed":   true,
		"canceled": true,
	}
}
