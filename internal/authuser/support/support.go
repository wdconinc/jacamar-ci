// Package support maintains shared information and methods to support the
// optional administratively maintained validation scripts/plugins.
// The process supports providing initialization values and retrieving
// potential overrides.
//
// NOTE: The goal of this package should be to move it to a new project,
// something like gitlab.com/ecp-ci/jacamar-support (name?).
package support

import (
	"github.com/go-playground/validator/v10"

	"gitlab.com/ecp-ci/jacamar-ci/pkg/rules"
)

// JobJWT contains key payload values from a CI_JOB_JWT whose signature and checksum
// have been validated by Jacamar.
type JobJWT struct {
	// JobID is the unique ID of the current job that GitLab uses internally.
	JobID string `env:"JWT_JOB_ID"`
	// NamespaceID is the unique ID given to a username or group name
	// that the current project belongs to.
	NamespaceID string `env:"JWT_NAMESPACE_ID"`
	// PipelineID is the unique ID of the current CI pipeline.
	PipelineID string `env:"JWT_PIPELINE_ID"`
	// ProjectID is the unique ID of the current project.
	ProjectID string `env:"JWT_PROJECT_ID"`
	// ProjectPath is the human readable namespace for the project.
	ProjectPath string `env:"JWT_PROJECT_PATH"`
	// UserEmail is the primary email of the user who started the job.
	UserEmail string `env:"JWT_USER_EMAIL"`
	// UserID is the identification number of the user who started the job.
	UserID string `env:"JWT_USER_ID"`
	// UserLogin is the login username of the user who started the job. Can
	// be user changed depending on server deployment (always verify before
	// trust this value).
	UserLogin string `env:"JWT_USER_LOGIN"`
}

// RunAsInit values are used to established user context for the upcoming
// authorization process.
type RunAsInit struct {
	// TargetUser is a user proposed account that can be the target for
	// downscoping if approved.
	TargetUser string `env:"RUNAS_TARGET_USER"`
	// CurrentUser is the currently identified local user account of the
	// CI trigger user. This can differ from the JWT's UserLogin depending
	// on configuration of the authorization flow.
	CurrentUser string `env:"RUNAS_CURRENT_USER"`
	// AuthToken the IdP supplied token during a federated workflow.
	AuthToken string `env:"FEDERATED_AUTH_TOKEN"`
	// FedUsername the IdP supplied username during a federated workflow.
	FedUsername string `env:"FEDERATED_USERNAME"`
	JobJWT
}

// RunAsOverride represents potential values that can be returned to Jacamar
// to override or influence authorization flow behaviors beyond a simple
// pass/fail result.
type RunAsOverride struct {
	// Username is the valid local account that will be the target henceforth
	// for the authorization process.
	Username string `json:"username" validate:"username"`
	// SharedGroup is an identified group that both the original requesting
	// user and the new target user.
	SharedGroup string `json:"shared" validate:"username"`
}

// Validator is used to ensure that all payload values confirm to
// Jacamar expectations.
func (ro RunAsOverride) Validator() error {
	v := validator.New()
	_ = v.RegisterValidation("username", rules.CheckUsername)
	return v.Struct(ro)
}
