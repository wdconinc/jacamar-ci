package utilities

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/augmenter"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
)

type AuthFileContents struct {
	Credentials map[string]AuthFileCredentials `json:"auths"`
}

type AuthFileCredentials struct {
	Auth     string `json:"auth"`
	Username string `json:"-"`
	Password string `json:"-"`
}

func ParseRegistryCredentials(env envparser.ExecutorEnv) (AuthFileContents, error) {
	afc := AuthFileContents{
		Credentials: make(map[string]AuthFileCredentials),
	}

	if env.RegistryCredentials == "" {
		return afc, nil
	}

	encodedCreds := strings.Split(env.RegistryCredentials, ",")
	for _, ec := range encodedCreds {
		tmp := strings.Split(ec, ":")
		if len(tmp) != 2 {
			return afc, errors.New("invalid registry credentials in stateful environment")
		}

		bURL, _ := base64.RawURLEncoding.DecodeString(tmp[0])
		bCreds, _ := base64.RawURLEncoding.DecodeString(tmp[1])

		tmpUP := strings.Split(string(bCreds), ":")
		if len(tmpUP) != 2 {
			return afc, errors.New("invalid username:password encoding")
		}

		afc.Credentials[string(bURL)] = AuthFileCredentials{
			Auth:     tmp[1],
			Username: tmpUP[0],
			Password: tmpUP[1],
		}
	}

	return afc, nil
}

// AuthVariables constructs a list of environment variables that are required to
// authenticate an image pull based upon the provided context.
func AuthVariables(
	env envparser.ExecutorEnv,
	image, userEnvKey, passEnvKey string,
	runnerImg bool,
) ([]string, error) {
	if !runnerImg {
		pass, pFound, _ := envparser.GetUserVar(passEnvKey, "")
		user, uFound, _ := envparser.GetUserVar(userEnvKey, "")
		if pFound && uFound {
			return []string{
				fmt.Sprintf("%s=%s", passEnvKey, prepVar(pass)),
				fmt.Sprintf("%s=%s", userEnvKey, prepVar(user)),
			}, nil
		}
	}

	afc, err := ParseRegistryCredentials(env)
	if err != nil {
		return []string{}, err
	}

	for k, v := range afc.Credentials {
		if strings.HasPrefix(image, k+"/") {
			return []string{
				fmt.Sprintf("%s='%s'", passEnvKey, v.Password),
				fmt.Sprintf("%s='%s'", userEnvKey, v.Username),
			}, nil
		}
	}

	return []string{}, nil
}

//

func prepVar(v string) string {
	// In this case an error will not result in an invalid response and
	// the error will surface itself in other ways more beneficial ways
	// during the job.
	s, _ := augmenter.ConstructUserArgs(v)
	return strings.TrimSpace(s)
}
