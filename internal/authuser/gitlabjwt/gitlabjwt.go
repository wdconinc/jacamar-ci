// Package gitlabjwt maintains a supported workflow for validating the signature and
// retrieving key claims found in the CI_JOB_JWT.
package gitlabjwt

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/square/go-jose"
	"gopkg.in/validator.v2"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

// Validator implements support for parsing and interacting with a GitLab supplied JWT.
type Validator interface {
	// Parse verifies the signature of a CI job JWT
	Parse() (Claims, error)
}

// Claims represent aspects of the JWT of interest to Jacamar.
type Claims struct {
	AuthToken   string `json:"auth_token"`
	FedUserName string `json:"federated_username"`
	JobID       string `json:"job_id"`
	NamespaceID string `json:"namespace_id"`
	PipelineID  string `json:"pipeline_id"`
	ProjectID   string `json:"project_id"`
	ProjectPath string `json:"project_path"`
	UserEmail   string `json:"user_email"`
	UserID      string `json:"user_id"`
	UserLogin   string `json:"user_login"`
	Subject     string `json:"sub"`

	jwt.StandardClaims
}

// Header represents key aspects of a JWT's header segment used during validation.
type Header struct {
	Alg string `json:"alg" validate:"regexp=^RS256$"`
	Kid string `json:"kid" validate:"regexp=^[a-zA-Z0-9\\-_\\.]"`
	Typ string `json:"typ" validate:"regexp=^JWT$"`
}

type job struct {
	encoded string
	jobid   string
	jwksURL string
}

// HTTPClient implements a client to obtain a response from an HTTP api endpoint.
type HTTPClient interface {
	Get(url string) (*http.Response, error)
}

var (
	client HTTPClient
)

// Factory generates a Validator for the environmentally supplied encoded JWT.
// A trusted Job ID as well base server URL (https://gitlab.example.gov)\
// must be supplied.
func Factory(req envparser.RequiredEnv) Validator {
	jPath := "-/jwks"
	if !strings.HasSuffix(req.ServerURL, "/") {
		jPath = "/-/jwks"
	}

	return job{
		encoded: req.CIJobJWT,
		jobid:   req.JobID,
		jwksURL: req.ServerURL + jPath,
	}
}

func (j job) Parse() (Claims, error) {
	header, err := checkHeader(j.encoded)
	if err != nil {
		return Claims{}, fmt.Errorf("unable to valid JWT header segment: %w", err)
	}

	key, err := j.fetchKey(header.Kid, header.Alg)
	if err != nil {
		return Claims{}, fmt.Errorf("unable to retrieve key from JWKS endpoint: %w", err)
	}

	return j.parseClaims(key)
}

func (j job) fetchKey(kid, alg string) (interface{}, error) {
	resp, err := client.Get(j.jwksURL)
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve response from %s: %w", j.jwksURL, err)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("request for JWKS failed with status %d", resp.StatusCode)
	}

	defer resp.Body.Close()
	jwks := new(jose.JSONWebKeySet)
	if err = json.NewDecoder(resp.Body).Decode(jwks); err != nil {
		return nil, fmt.Errorf("failed decode, %w", err)
	}
	keys := jwks.Key(kid)

	if len(keys) != 1 {
		return nil, fmt.Errorf("no matching entry for kid %s found", kid)
	}
	if (keys[0]).Algorithm != alg {
		return nil, fmt.Errorf(
			"algorithm expected by JWKS (%s) does not match JWT (%s)",
			(keys[0]).Algorithm, alg,
		)
	}

	return (keys[0]).Key, nil
}

func (j job) parseClaims(key interface{}) (Claims, error) {
	jc := Claims{}
	_, err := jwt.ParseWithClaims(j.encoded, &jc, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			// We should catch this case when fetching the keys from JWKS.
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return key, nil
	})
	if err != nil {
		return Claims{}, fmt.Errorf("failed to validated GitLab JWT: %w", err)
	} else if jc == (Claims{}) {
		return Claims{}, errors.New("failed to establish GitLabClaims from JWT")
	} else if jc.JobID != j.jobid {
		return Claims{}, fmt.Errorf("stolen JWT detected from job id %s", jc.JobID)
	} else if jc.checkSubject() {
		return Claims{}, errors.New("unsupported JWT subject detected")
	}

	return jc, nil
}

func checkHeader(encoded string) (Header, error) {
	header := Header{}
	seg, err := jwt.DecodeSegment(strings.Split(encoded, ".")[0])
	if err != nil {
		return header, fmt.Errorf("unable to decode: %w", err)
	}

	if err := json.Unmarshal(seg, &header); err != nil {
		return header, fmt.Errorf("unable to unmarshal JSON: %w", err)
	}

	if err := validator.Validate(header); err != nil {
		return header, fmt.Errorf("unable to validate contents: %w", err)
	}

	return header, nil
}

func (c Claims) checkSubject() bool {
	return c.Subject == "" || c.Subject != fmt.Sprintf("job_%s", c.JobID)
}

func init() {
	client = &http.Client{Timeout: time.Second * 10}
}
