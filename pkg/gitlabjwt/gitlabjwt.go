// Package gitlabjwt maintains a supported workflow for validating the signature and
// claims found in the CI_JOB_JWT. This JWT is validated against the public keys found
// on a JWKS endpoint (e.g., https://gitlab.example.com/-/jwks). Any values identified
// within the claim are additionally parsed using a validator.
//
// Example code:
//
//      func VerifyJWT(encoded, jobID string) (gitlabjwt.Claims, error) {
//          opt : = gitlabjwt.Options{
//		            JobID: jobID,
//                  TLSCAFile: "/dir/custom.crt",
//          }
//          valid, err := opt.NewValidator(encoded,	"https://gitlab.com")
//          if err != nil {
//              return gitlabjwt.Claims{}, err
//          }
//
//			return gj.Parse()
//      }
//
package gitlabjwt

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v4"

	"gitlab.com/ecp-ci/jacamar-ci/internal/gitwebapis"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/rules"
)

var v *validator.Validate

const (
	maxDelay = 1 * time.Hour
)

// Options offers optional configurations that can be used to influence the
// Validator creation/workflows.
type Options struct {
	// JobID used to ensure the provided JWT aligns with a second source.
	JobID string
	// TLSCAFile file container necessary certificates for HTTPS communications.
	TLSCAFile string
	// ExpDelay indicates any potentially allowed delay in the expiration.
	ExpDelay time.Duration

	caCertPool *x509.CertPool
}

// Validator implements support for parsing and interacting with a GitLab supplied JWT.
type Validator interface {
	// Parse verifies the signature of a CI job JWT as well as the validity of all claims
	// in the payload by ensuring their expected structure.
	Parse() (Claims, error)
}

type job struct {
	encoded  string
	jobID    string
	jwksURL  string
	expDelay time.Duration

	client gitwebapis.Client
}

// NewValidator generates a Validator for the supplied Client details coupled the encoded
// JWT and target GitLab server URL.
func (o Options) NewValidator(encoded, serverURL string) (Validator, error) {
	if o.TLSCAFile != "" {
		cf, err := ioutil.ReadFile(o.TLSCAFile)
		if err != nil {
			return nil, fmt.Errorf("invalid TLS CA file supplied: %w", err)
		}

		certPool := x509.NewCertPool()
		certPool.AppendCertsFromPEM(cf)
		o.caCertPool = certPool
	}

	// Always cap the maximum delay that can be observed.
	if o.ExpDelay > maxDelay {
		return nil, fmt.Errorf("configured ExpDelay surpass maximum %v duration", maxDelay)
	}

	return o.build(encoded, serverURL), nil
}

func (o Options) build(encoded, serverURL string) job {
	u, _ := url.Parse(serverURL)
	u.Path = strings.TrimRightFunc(u.Path, func(r rune) bool {
		return r == '/'
	}) + "/-/jwks"

	return job{
		encoded:  encoded,
		jobID:    o.JobID,
		jwksURL:  u.String(),
		client:   o.web(),
		expDelay: o.ExpDelay,
	}
}

func (o Options) web() gitwebapis.Client {
	if o.caCertPool != nil {
		return gitwebapis.CustomClient(&http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					RootCAs:    o.caCertPool,
					MinVersion: tls.VersionTLS12,
				},
			},
		})
	}

	return gitwebapis.DefaultClient()
}

func (j job) Parse() (Claims, error) {
	header, err := checkHeader(j.encoded)
	if err != nil {
		return Claims{}, fmt.Errorf("unable to validate JWT header: %w", err)
	}

	key, err := j.fetchKey(header.Kid, header.Alg)
	if err != nil {
		return Claims{}, fmt.Errorf("unable to retrieve key from JWKS endpoint: %w", err)
	}

	return j.parseClaims(key)
}

func (j job) parseClaims(key interface{}) (jc Claims, err error) {
	token, err := jwt.ParseWithClaims(j.encoded, &jc, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			// We've previously validated the 'alg' in the Header structure.
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return key, nil
	})

	if err == nil && token.Valid {
		err = j.verifications(jc)
	}

	return
}

// verifications enforces all CI_JOB_JWT specific verification steps, not handled
// by the 'golang-jwt/jwt' package.
func (j job) verifications(jc Claims) (err error) {
	now := time.Now()

	if err = jc.verifyExpiresAt(now, j.expDelay); err != nil {
		return
	} else if err = jc.verifyNotBefore(now); err != nil {
		return
	} else if err = jc.verifyJobID(j.jobID); err != nil {
		return
	} else if err = jc.verifySubject(); err != nil {
		return
	}

	return v.Struct(jc)
}

func init() {
	v = validator.New()

	_ = v.RegisterValidation("kid", rules.CheckKID)
	_ = v.RegisterValidation("username", rules.CheckUsername)
	_ = v.RegisterValidation("projectPath", rules.CheckProjectPath)
	_ = v.RegisterValidation("authToken", rules.CheckAuthToken)
	_ = v.RegisterValidation("pipelineSource", rules.CheckPipelineSource)
}
