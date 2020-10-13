package runas

import (
	"io/ioutil"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

type runasTests struct {
	script      string
	tarUsername string
	curUsername string

	assertError   func(t *testing.T, err error)
	assertPayload func(t *testing.T, pay Payload)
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
if [ "$#" -eq 1 ]; then
	user="$1"
	if [ "$user" == "gitlabUser" ] ; then
		echo '{"username": "newUser"}'
		exit 0
	elif [ "$user" == "jsonError" ] ; then
		echo '"username": 123}'
		exit 0
	elif [ "$user" == "sharedGroup" ] ; then
		echo '{"username": "newUser", "sharedgroup": "test"}'
		exit 0
	elif [ "$user" == "norunas" ] ; then
		exit 0
	fi
elif [ "$#" -eq 2 ]; then
	user="$2"
	service_account="$1"
else
    exit 1
fi
if [ "$service_account" == "passTest" ] ; then
	exit 0
fi
echo "account error message"
exit 1
`

func Test_validationScript(t *testing.T) {
	filename := createFile(t, "validationScript", script)
	defer os.Remove(filename)

	tests := map[string]runasTests{
		"no script provided": {
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "no validation script defined, please verify your configuration")
			},
		},
		"no current user specified": {
			script:      filename,
			tarUsername: "target",
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unexpected system error encountered, no current user can be identified")
			},
		},
		"passing, valid script user + target": {
			script:      filename,
			tarUsername: "passTest",
			curUsername: "gitlabUser",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertPayload: func(t *testing.T, pay Payload) {
				assert.Equal(t, "passTest", pay.Username)
				assert.Equal(t, "", pay.Sharedgroup)
			},
		},
		"passing, valid user only": {
			script:      filename,
			curUsername: "gitlabUser",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertPayload: func(t *testing.T, pay Payload) {
				assert.Equal(t, "newUser", pay.Username)
				assert.Equal(t, "", pay.Sharedgroup)
			},
		},
		"failing, invalid user + target": {
			script:      filename,
			curUsername: "badUser",
			tarUsername: "random",
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"failing, user + invalid target": {
			script:      filename,
			curUsername: "gitlabUser",
			tarUsername: "random",
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "runas validation failed, random unable run on this system: account error message")
			},
		},
		"failing, unable to unmarshel json returned": {
			script:      filename,
			curUsername: "jsonError",
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "invalid JSON returned by validate auth script, please contact your administrator")
			},
		},
		"passing, shared group provided": {
			script:      filename,
			curUsername: "sharedGroup",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertPayload: func(t *testing.T, pay Payload) {
				assert.Equal(t, "newUser", pay.Username)
				assert.Equal(t, "test", pay.Sharedgroup)
			},
		},
		"passing, no payload or target username provided": {
			script:      filename,
			curUsername: "norunas",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertPayload: func(t *testing.T, pay Payload) {
				assert.Equal(t, "norunas", pay.Username)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			pay, err := validationScript(tt.script, tt.tarUsername, tt.curUsername)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}

			if tt.assertPayload != nil {
				tt.assertPayload(t, pay)
			}
		})
	}
}
