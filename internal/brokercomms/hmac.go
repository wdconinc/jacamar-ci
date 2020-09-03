package brokercomms

import (
	"errors"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

// HMAC represent the implementation and support for the JWT
// signing method. Implements a Registerer internface.
type HMAC struct {
	encoded string
	url     string
	jobData JobData
}

func supportedHMAC() map[string]bool {
	return map[string]bool{
		"HS256": true,
		"HS384": true,
		"HS512": true,
	}
}

// JacamarJWT returns the signed and encoded JWT.
func (h *HMAC) JacamarJWT() string {
	return h.encoded
}

// PostJWT posts the endoed JWT to the target broker instance.
func (h *HMAC) PostJWT() error {
	return h.jobData.postJob(h.url, h.encoded)
}

func newHMAC(cfg configure.Broker, req envparser.RequiredEnv, username string) (*HMAC, error) {
	token := tokenClaims(cfg, username, req.JobID)
	encoded, err := token.SignedString([]byte(cfg.Secret))
	if err != nil {
		return nil, errors.New("failed to sign Jacamar JWT, please verify HMAC configuration")
	}

	return &HMAC{
		encoded: encoded,
		url:     cfg.URL,
		jobData: JobData{
			JobToken: req.JobToken,
			JobJwt:   req.CIJobJWT,
		},
	}, nil
}
