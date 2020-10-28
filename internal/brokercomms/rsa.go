package brokercomms

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"io/ioutil"

	"github.com/dgrijalva/jwt-go"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

// RSA represent the implementation and support for the JWT
// signing method. Implements a Registerer interface.
type RSA struct {
	encoded string
	url     string
	jobData JobData
}

func supportedRSA() map[string]bool {
	return map[string]bool{
		"RS256": true,
		"RS384": true,
		"RS512": true,
	}
}

// JacamarJWT returns the signed and encoded JWT.
func (r *RSA) JacamarJWT() string {
	return r.encoded
}

// PostJWT posts the encoded JWT to the target broker instance.
func (r *RSA) PostJWT() error {
	return r.jobData.postJob(r.url, r.encoded)
}

func fetchKey(cfg configure.Broker) (*rsa.PrivateKey, error) {
	contents, err := ioutil.ReadFile(cfg.PEMFile)
	if err != nil {
		return nil, err
	}

	return jwt.ParseRSAPrivateKeyFromPEM(contents)
}

func newRSA(
	cfg configure.Broker,
	req envparser.RequiredEnv,
	username string,
	sLog logging.Logger,
) (*RSA, error) {
	key, err := fetchKey(cfg)
	if err != nil {
		sLog.Debug(fmt.Sprintf("failed fetchKey (%s): %v", cfg.PEMFile, err))
		return nil, errors.New(
			"failed to retrieve PEM, please verify RSA configuration",
		)
	}

	token := tokenClaims(cfg, username, req.JobID)
	encoded, err := token.SignedString(key)
	if err != nil {
		sLog.Debug(fmt.Sprintf("failed SignString: %v", err))
		return nil, errors.New(
			"failed to sign Jacamar JWT, please verify RSA configuration",
		)
	}

	return &RSA{
		encoded: encoded,
		url:     cfg.URL,
		jobData: JobData{
			JobToken: req.JobToken,
			JobJwt:   req.CIJobJWT,
		},
	}, nil
}
