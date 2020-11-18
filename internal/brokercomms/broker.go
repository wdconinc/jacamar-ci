// Package brokercomms maintains functionality required to generate and register an identifier
// with a configured CI token broker instance. There is no validation steps for the CI job
// token or JWT. It is expected that these steps have taken place earlier in the process.
package brokercomms

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

// Registerer interface supports the identification and POST request
// associated with a created/signed Jacamar JWT. This is only meant
// to target the broker service at which Jacamar has been previously
// registered outside of the job flow.
type Registerer interface {
	// JobBrokerToken returns the unique and hashed job identifier that can be
	// provided the CI user.
	JobBrokerToken() string
	// PostJob will register the unique job identifier to the configured broker
	// service via a POST request.
	PostJob() error
}

// JobData represent the body of a /-/broker/job POST request.
type JobData struct {
	// BrokerToken is a required unique value that is used by Jacamar to identify a job and
	// signify desire to leverage the Token/JWT. Is is expected to be a SHA-256 hash of
	// the CI_JOB_JWT and will be verified by the broker.
	BrokerToken string `json:"broker_token"`
	// JobToken is the GitLab issued ci job token.
	JobToken string `json:"ci_job_token"`
	// ServiceUser is the GitLab username who has been identified by the runner as
	// the target local service (RunAs) user. This account's access credentials
	// are used to validate incoming requests.
	ServiceUser string `json:"service_user"`
}

// HTTPClient implements a client to post a HTTP api endpoint.
type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

var (
	client HTTPClient
)

// NewJob based upon the Jacamar configuration will create a proper identifier and
// establish a functional Registerer interface by which interactions with the broker
// can be established. Note, you must invoke the functions through the interface to
// in order to ensure that the desired job is registered with the service.
func NewJob(cfg configure.Broker, req envparser.RequiredEnv, username string) Registerer {
	b := sha256.Sum256([]byte(req.CIJobJWT))

	return &ciJobJWT{
		encoded: req.CIJobJWT,
		url:     cfg.URL,
		j: JobData{
			BrokerToken: hex.EncodeToString(b[:]),
			JobToken:    req.JobToken,
			ServiceUser: username,
		},
	}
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

type ciJobJWT struct {
	encoded string
	url     string
	j       JobData
}

func (c ciJobJWT) JobBrokerToken() string {
	return c.j.BrokerToken
}

func (c ciJobJWT) PostJob() error {
	return c.j.postJob(c.url, c.encoded)
}

func init() {
	client = &http.Client{Timeout: time.Second * 10}
}
