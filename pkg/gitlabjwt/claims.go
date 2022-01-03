package gitlabjwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// Claims details CI job level information established based upon a verified CI_JOB_JWT.
// Source: https://docs.gitlab.com/ee/ci/examples/authenticating-with-hashicorp-vault/
type Claims struct {
	// NamespaceID unique identification for group/user level path.
	NamespaceID string `json:"namespace_id" validate:"required,number" env:"JWT_NAMESPACE_ID"`
	// ProjectID unique identification for project.
	ProjectID string `json:"project_id" validate:"required,number" env:"JWT_PROJECT_ID"`
	// ProjectPath full path (e.g., group/project).
	ProjectPath string `json:"project_path" validate:"projectPath" env:"JWT_PROJECT_PATH"`
	// UserID unique identification for job trigger user.
	UserID string `json:"user_id" validate:"required,number" env:"JWT_USER_ID"`
	// UserEmail is the primary email account for job trigger user.
	UserEmail string `json:"user_email" validate:"email" env:"JWT_USER_EMAIL"`
	// UserLogin username for job trigger user.
	UserLogin string `json:"user_login" validate:"required,username" env:"JWT_USER_LOGIN"`
	// PipelineID unique identification.
	PipelineID string `json:"pipeline_id" validate:"required,number" env:"JWT_PIPELINE_ID"`
	// PipelineSource is the GitLab CI pipeline source.
	PipelineSource string `json:"pipeline_source" validate:"pipelineSource" env:"JWT_PIPELINE_SOURCE"`
	// JobID unique identification for current job.
	JobID string `json:"job_id" validate:"required,number" env:"JWT_JOB_ID"`

	// OverrideClaims https://tools.ietf.org/html/rfc7519#section-4.1
	OverrideClaims

	// AuthToken is an optional token established during federation by the auth source.
	AuthToken string `json:"auth_token" validate:"authToken"`
	// FedUserName is an optional username established during federation by the auth source.
	FedUserName string `json:"federated_username" validate:"username"`
}

type OverrideClaims struct {
	// Issuer (iss) https://tools.ietf.org/html/rfc7519#section-4.1
	Issuer string `json:"iss,omitempty"`
	// Subject (sub) https://tools.ietf.org/html/rfc7519#section-4.1
	Subject string `json:"sub,omitempty"`
	// JWTID (jti) https://tools.ietf.org/html/rfc7519#section-4.1
	JWTID string `json:"jti,omitempty"`
	// ExpiresAt (exp) https://tools.ietf.org/html/rfc7519#section-4.1
	ExpiresAt *jwt.NumericDate `json:"exp,omitempty"`
	// NotBefore (nbf) https://tools.ietf.org/html/rfc7519#section-4.1
	NotBefore *jwt.NumericDate `json:"nbf,omitempty"`
	// IssuedAt (iat) https://tools.ietf.org/html/rfc7519#section-4.1
	IssuedAt *jwt.NumericDate `json:"iat,omitempty"`
}

func (o OverrideClaims) Valid() error {
	// Pass any registered claims that will be left unverified to the JWT package.
	rc := jwt.RegisteredClaims{
		Issuer:   o.Issuer,
		Subject:  o.Subject,
		IssuedAt: o.IssuedAt,
	}

	return rc.Valid()
}

func (c Claims) verifyExpiresAt(now time.Time, delay time.Duration) error {
	if c.ExpiresAt == nil {
		return errors.New("missing expiration (exp)")
	}

	if delay > 0*time.Second {
		c.ExpiresAt.Time = c.ExpiresAt.Time.Add(delay)
	}

	if !now.Before(c.ExpiresAt.Time) {
		diff := now.Sub(c.ExpiresAt.Time)
		round, _ := time.ParseDuration("1m")
		return fmt.Errorf("token expired by: %v", diff.Round(round).String())
	}

	return nil
}

func (c Claims) verifyNotBefore(now time.Time) error {
	if c.NotBefore == nil {
		return errors.New("missing not valid before (nbf)")
	}

	// Provide an additional 30-second window to for minor differences.
	now = now.Add(30 * time.Second)
	if now.Before(c.NotBefore.Time) {
		diff := c.NotBefore.Time.Sub(now)
		round, _ := time.ParseDuration("1s")
		return fmt.Errorf("token used before issued by: %v", diff.Round(round).String())
	}

	return nil
}

func (c Claims) verifySubject() (err error) {
	if c.Subject == "" {
		err = errors.New("missing subject (sub)")
	} else if c.Subject != fmt.Sprintf("job_%s", c.JobID) {
		err = errors.New("subject (sub) conflicts with JobID")
	}

	return
}

func (c Claims) verifyJobID(trustedID string) (err error) {
	if c.JobID == "" {
		err = errors.New("missing Job ID (job_id)")
	} else if c.JobID != trustedID {
		err = errors.New("stolen JWT detected")
	}

	return
}
