package utils

import (
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/arguments"
	"gitlab.com/ecp-ci/jacamar-ci/internal/gitwebapis"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_gitwebapis"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_logging"
	jacamartst "gitlab.com/ecp-ci/jacamar-ci/tools/jacamar-testing"
)

type reportTests struct {
	gitlabArgs arguments.ReportGitLabCmd
	githubArgs arguments.ReportGitHubCmd
	msg        logging.Messenger
	targetEnv  map[string]string

	mockClient func() gitwebapis.Client

	assertError func(*testing.T, error)
}

func Test_reportGitLabStatus(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	msg := mock_logging.NewMockMessenger(ctrl)
	msg.EXPECT().Notify("Generating status report for GitLab").AnyTimes()
	msg.EXPECT().Stdout("API URL: https://example.com/gitlab/api/v4/projects/123/statuses/sha").AnyTimes()
	msg.EXPECT().Stdout("API URL: https://gitlab.example.com/api/v4/projects/123/statuses/sha").AnyTimes()
	msg.EXPECT().Stdout("Status successfully reported.").AnyTimes()

	tests := map[string]reportTests{
		"invalid URL parsed": {
			gitlabArgs: arguments.ReportGitLabCmd{
				TargetGitLabURL: "example.com\n",
			},
			msg: msg,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "invalid target URL provided: parse \"example.com\\n\": net/url: invalid control character in URL")
			},
		},
		"insecure URL parsed": {
			gitlabArgs: arguments.ReportGitLabCmd{
				TargetGitLabURL: "http://gitlab.example.com",
			},
			msg: msg,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "invalid target URL provided: insecure host URL (http://gitlab.example.com) detected")
			},
		},
		"invalid job status": {
			targetEnv: map[string]string{
				"CI_COMMIT_SHA":   "sha",
				"CI_PIPELINE_URL": "https://example.com",
			},
			gitlabArgs: arguments.ReportGitLabCmd{
				TargetGitLabURL: "https://gitlab.example.com",
				JobStatus:       "test",
			},
			msg: msg,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "invalid job status encountered: test")
			},
		},
		"valid request": {
			targetEnv: map[string]string{
				"CI_COMMIT_SHA":   "sha",
				"CI_PIPELINE_URL": "https://example.com",
			},
			gitlabArgs: arguments.ReportGitLabCmd{
				TargetGitLabURL: "https://gitlab.example.com",
				TargetJobName:   "example",
				TargetProjectID: "123",
				JobStatus:       "success",
				APIToken:        "T0k3n",
			},
			msg: msg,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			mockClient: func() gitwebapis.Client {
				client := mock_gitwebapis.NewMockClient(ctrl)
				client.EXPECT().PostBody(
					"https://gitlab.example.com/api/v4/projects/123/statuses/sha",
					map[string]string{
						"PRIVATE-TOKEN": "T0k3n",
						"CONTENT-TYPE":  "application/json",
					},
					gomock.Any(),
				).Return(nil)
				return client
			},
		},
		"400 response request": {
			targetEnv: map[string]string{
				"CI_COMMIT_SHA":            "sha",
				"CI_PIPELINE_URL":          "https://example.com",
				"BUILDSTATUS_TOKEN_GITLAB": "T0k3n",
			},
			gitlabArgs: arguments.ReportGitLabCmd{
				TargetGitLabURL: "https://example.com/gitlab/",
				TargetJobName:   "example",
				TargetProjectID: "123",
				JobStatus:       "success",
				APIToken:        "T0k3n",
			},
			msg: msg,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "invalid response (400) received from http request: example error")
			},
			mockClient: func() gitwebapis.Client {
				client := mock_gitwebapis.NewMockClient(ctrl)
				client.EXPECT().PostBody(
					"https://example.com/gitlab/api/v4/projects/123/statuses/sha",
					map[string]string{
						"PRIVATE-TOKEN": "T0k3n",
						"CONTENT-TYPE":  "application/json",
					},
					gomock.Any(),
				).Return(errors.New("invalid response (400) received from http request: example error"))
				return client
			},
		},
		"error in request": {
			targetEnv: map[string]string{
				"CI_COMMIT_SHA":   "sha",
				"CI_PIPELINE_URL": "https://example.com",
			},
			gitlabArgs: arguments.ReportGitLabCmd{
				TargetGitLabURL: "https://example.com/gitlab/",
				TargetJobName:   "example",
				TargetProjectID: "123",
				JobStatus:       "success",
				APIToken:        "T0k3n",
			},
			msg: msg,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to complete http request: example error")
			},
			mockClient: func() gitwebapis.Client {
				client := mock_gitwebapis.NewMockClient(ctrl)
				client.EXPECT().PostBody(
					"https://example.com/gitlab/api/v4/projects/123/statuses/sha",
					map[string]string{
						"PRIVATE-TOKEN": "T0k3n",
						"CONTENT-TYPE":  "application/json",
					},
					gomock.Any(),
				).Return(errors.New("unable to complete http request: example error"))
				return client
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			jacamartst.SetEnv(tt.targetEnv)
			defer jacamartst.UnsetEnv(tt.targetEnv)

			if tt.mockClient != nil {
				client = tt.mockClient()
			} else {
				client = gitwebapis.DefaultClient()
			}

			err := reportGitLabStatus(tt.gitlabArgs, tt.msg)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}

	t.Run("missing required env", func(t *testing.T) {
		targetEnv := map[string]string{
			"CI_COMMIT_SHA": "sha",
		}
		jacamartst.SetEnv(targetEnv)
		defer jacamartst.UnsetEnv(targetEnv)

		err := reportGitLabStatus(arguments.ReportGitLabCmd{
			TargetGitLabURL: "https://example.com/gitlab/",
			JobStatus:       "failed",
		}, msg)
		assert.EqualError(t, err, "missing expected environment variable CI_PIPELINE_URL")
	})
}

func Test_reportGitHubStatus(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	msg := mock_logging.NewMockMessenger(ctrl)
	msg.EXPECT().Notify("Generating status report for GitHub").AnyTimes()
	msg.EXPECT().Stdout("API URL: https://api.github.com/repos/owner/project/statuses/sha").AnyTimes()
	msg.EXPECT().Stdout("Status successfully reported.").AnyTimes()

	tests := map[string]reportTests{
		"invalid job status": {
			targetEnv: map[string]string{
				"CI_COMMIT_SHA":   "sha",
				"CI_PIPELINE_URL": "https://example.com",
			},
			githubArgs: arguments.ReportGitHubCmd{
				JobStatus: "test",
			},
			msg: msg,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "invalid job status encountered: test")
			},
		},
		"valid request": {
			targetEnv: map[string]string{
				"CI_COMMIT_SHA":   "sha",
				"CI_PIPELINE_URL": "https://example.com",
			},
			githubArgs: arguments.ReportGitHubCmd{
				TargetJobName: "example",
				TargetOwner:   "owner",
				TargetProject: "project",
				JobStatus:     "success",
				APIToken:      "T0k3n",
			},
			msg: msg,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			mockClient: func() gitwebapis.Client {
				client := mock_gitwebapis.NewMockClient(ctrl)
				client.EXPECT().PostBody(
					"https://api.github.com/repos/owner/project/statuses/sha",
					map[string]string{
						"Authorization": "token T0k3n",
						"Accept":        "application/vnd.github.v3+json",
					},
					gomock.Any(),
				).Return(nil)
				return client
			},
		},
		"400 response request": {
			targetEnv: map[string]string{
				"CI_COMMIT_SHA":            "sha",
				"CI_PIPELINE_URL":          "https://example.com",
				"BUILDSTATUS_TOKEN_GITLAB": "T0k3n",
			},
			githubArgs: arguments.ReportGitHubCmd{
				TargetJobName: "example",
				TargetOwner:   "owner",
				TargetProject: "project",
				JobStatus:     "success",
				APIToken:      "T0k3n",
			},
			msg: msg,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "invalid response (400) received from http request: example error")
			},
			mockClient: func() gitwebapis.Client {
				client := mock_gitwebapis.NewMockClient(ctrl)
				client.EXPECT().PostBody(
					"https://api.github.com/repos/owner/project/statuses/sha",
					map[string]string{
						"Authorization": "token T0k3n",
						"Accept":        "application/vnd.github.v3+json",
					},
					gomock.Any(),
				).Return(errors.New("invalid response (400) received from http request: example error"))
				return client
			},
		},
		"error in request": {
			targetEnv: map[string]string{
				"CI_COMMIT_SHA":   "sha",
				"CI_PIPELINE_URL": "https://example.com",
			},
			githubArgs: arguments.ReportGitHubCmd{
				TargetJobName: "example",
				TargetOwner:   "owner",
				TargetProject: "project",
				JobStatus:     "success",
				APIToken:      "T0k3n",
			},
			msg: msg,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to complete http request: example error")
			},
			mockClient: func() gitwebapis.Client {
				client := mock_gitwebapis.NewMockClient(ctrl)
				client.EXPECT().PostBody(
					"https://api.github.com/repos/owner/project/statuses/sha",
					map[string]string{
						"Authorization": "token T0k3n",
						"Accept":        "application/vnd.github.v3+json",
					},
					gomock.Any(),
				).Return(errors.New("unable to complete http request: example error"))
				return client
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			jacamartst.SetEnv(tt.targetEnv)
			defer jacamartst.UnsetEnv(tt.targetEnv)

			if tt.mockClient != nil {
				client = tt.mockClient()
			} else {
				client = gitwebapis.DefaultClient()
			}

			err := reportGitHubStatus(tt.githubArgs, tt.msg)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}

	t.Run("missing required env", func(t *testing.T) {
		targetEnv := map[string]string{
			"CI_JOB_NAME":   "name",
			"CI_COMMIT_SHA": "sha",
		}
		jacamartst.SetEnv(targetEnv)
		defer jacamartst.UnsetEnv(targetEnv)

		err := reportGitHubStatus(arguments.ReportGitHubCmd{
			JobStatus: "error",
		}, msg)
		assert.EqualError(t, err, "missing expected environment variable CI_PIPELINE_URL")
	})
}
