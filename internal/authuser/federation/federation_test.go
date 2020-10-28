package federation

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	jacamartst "gitlab.com/ecp-ci/jacamar-ci/tools/jacamar-testing"
)

type fedTests struct {
	script      string
	authToken   string
	fedUsername string

	assertError   func(*testing.T, error)
	assertPayload func(*testing.T, Payload)
}

var script = `#!/bin/bash
token=${GITLAB_AUTH_TOKEN}
user="$1"
if [ "$user" == "fedUser" ] ; then
	if [ "$token" == "abc123" ] ; then
			exit 0
	elif [ "$token" == "jsonError" ]; then
		echo '"username": 123}'
		exit 0
	elif [ "$token" == "override" ]; then
		echo '{"username": "overUser"}'
		exit 0
	fi
	echo "token error message"
	exit 1
elif [ "$user" == "checkEnv" ]; then
	if [ -z "$CUSTOM_ENV_TEST" ]; then
		exit 0
	fi
	exit 1
fi
exit 1
`

func Test_validationScript(t *testing.T) {
	filename := jacamartst.WriteTmpFile(t, "validationScript", script)

	tests := map[string]fedTests{
		"no authToken provided": {
			script:      filename,
			fedUsername: "fedUser",
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"invalid script provided": {
			script:      "/not/a/file.bash",
			fedUsername: "fedUser",
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"no federation username provided": {
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					"no federated username provided, please verify your social sign and IdP",
				)
			},
		},
		"working script and valid username/authToken": {
			script:      filename,
			authToken:   "abc123",
			fedUsername: "fedUser",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertPayload: func(t *testing.T, pay Payload) {
				assert.Equal(t, "fedUser", pay.Username)
			},
		},
		"verify CUSTOM_ENV stripped from environment": {
			script:      filename,
			fedUsername: "checkEnv",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"no script defined, federation username provided": {
			fedUsername: "user",
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"invalid token provided to script": {
			script:      filename,
			authToken:   "badToken",
			fedUsername: "fedUser",
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					"federation validation failed, fedUser unable run on this system: token error message",
				)
			},
		},
		"valid JSON and username overrode by payload": {
			script:      filename,
			authToken:   "override",
			fedUsername: "fedUser",
			assertPayload: func(t *testing.T, pay Payload) {
				assert.Equal(t, "overUser", pay.Username)
			},
		},
		"invalid JSON found in payload returned": {
			script:      filename,
			authToken:   "jsonError",
			fedUsername: "fedUser",
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					"invalid JSON returned by auth script, please contact your administrator",
				)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			os.Setenv("CUSTOM_ENV_TEST", "example")
			defer os.Unsetenv("CUSTOM_ENV_TEST")

			pay, err := validationScript(tt.script, tt.authToken, tt.fedUsername)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}

			if tt.assertPayload != nil {
				tt.assertPayload(t, pay)
			}
		})
	}
}
