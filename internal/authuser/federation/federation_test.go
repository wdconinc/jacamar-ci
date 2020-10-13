package federation

import (
	"io/ioutil"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

type fedTests struct {
	script      string
	authtoken   string
	fedUsername string

	assertError   func(*testing.T, error)
	assertPayload func(*testing.T, Payload)
}

func createFile(t *testing.T, pattern, contents string) string {
	f, err := ioutil.TempFile("/tmp", pattern)
	assert.NoError(t, err, "failed to create test file")
	defer f.Close()
	os.Chmod(f.Name(), 0700)
	_, err = f.WriteString(contents)
	assert.NoError(t, err, "failed to write to test file")
	return f.Name()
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
	filename := createFile(t, "validationScript", script)
	defer os.Remove(filename)

	tests := map[string]fedTests{
		"no authtoken provided": {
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
				assert.EqualError(t, err, "no federated username provided, please verify your social sign and IdP")
			},
		},
		"workking script and valid username/authtoken": {
			script:      filename,
			authtoken:   "abc123",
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
				assert.NoError(t, err)
			},
		},
		"invalid token provided to script": {
			script:      filename,
			authtoken:   "badToken",
			fedUsername: "fedUser",
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "federation validation failed, fedUser unable run on this system: token error message")
			},
		},
		"valid JSON and username overrode by payload": {
			script:      filename,
			authtoken:   "override",
			fedUsername: "fedUser",
			assertPayload: func(t *testing.T, pay Payload) {
				assert.Equal(t, "overUser", pay.Username)
			},
		},
		"invalid JSON found in payload returned": {
			script:      filename,
			authtoken:   "jsonError",
			fedUsername: "fedUser",
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "invalid JSON returned by validate auth script, please contact your administrator")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			os.Setenv("CUSTOM_ENV_TEST", "example")
			defer os.Unsetenv("CUSTOM_ENV_TEST")

			pay, err := validationScript(tt.script, tt.authtoken, tt.fedUsername)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}

			if tt.assertPayload != nil {
				tt.assertPayload(t, pay)
			}
		})
	}
}
