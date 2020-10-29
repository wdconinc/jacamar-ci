// Package brokercomms maintains functionality required to generate and register a Jacamar
// JWT for purposes of establishing communication with a token broker service.
package brokercomms

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/dgrijalva/jwt-go"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

const (
	// expiration is a default time duration for any generated JWT.
	expiration = time.Minute * time.Duration(5)
)

// Registerer interface supports the identification and POST request
// associated with a created/signed Jacamar JWT. This is only meant
// to target the broker service at which Jacamar has been previously
// registered outside of the job flow.
type Registerer interface {
	JacamarJWT() string
	PostJWT() error
}

// JobData represent the body of a /-/broker/job POST request.
type JobData struct {
	JobToken string `json:"ci_job_token,omitempty"`
	JobJwt   string `json:"ci_job_jwt,omitempty"`
}

// HTTPClient implements a client to post a HTTP api endpoint.
type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

var (
	client HTTPClient
)

// NewJob based upon the Jacamar configuration will generate a signed and encoded
// JWT for use with the token broker service along with defining a supporting
// interface for communications with the broker.
func NewJob(
	cfg configure.Broker,
	req envparser.RequiredEnv,
	username string,
	sLog logging.Logger,
) (Registerer, error) {
	switch {
	case supportedRSA()[cfg.Alg]:
		return newRSA(cfg, req, username, sLog)
	}

	return nil, fmt.Errorf(
		"unsupported alg (%s) defined for broker configuration", cfg.Alg,
	)
}

func tokenClaims(cfg configure.Broker, username, jobID string) *jwt.Token {
	token := jwt.NewWithClaims(jwt.GetSigningMethod(cfg.Alg), jwt.MapClaims{
		"ci_job_id":    jobID,
		"service_user": username,
		"nbf":          time.Now().Unix(),
		// "exp" will only be checked during registration, else the broker will rely
		// only on the expiration identified by the CI_JOB_JWT.
		"exp": time.Now().Add(expiration).Unix(),
	})
	token.Header["kid"] = cfg.Kid
	return token
}

func (j JobData) postJob(url, token string) error {
	reqBody, err := json.Marshal(&j)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx, "POST",
		url+"-/broker/job", bytes.NewBuffer(reqBody),
	)
	if err != nil {
		return err
	}
	defer req.Body.Close()

	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(token, "")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("failed to post job data to broker, %s", resp.Status)
	}
	return nil
}

func init() {
	client = &http.Client{Timeout: time.Second * 10}
}
