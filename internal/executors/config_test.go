package executors

import (
	"fmt"
	"os"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func Test_configJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	host, _ := os.Hostname()

	tests := map[string]executorsTests{
		"unable to buildState with authorized interface": {
			auth: emptyAuth(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"valid job state identified and return (JSON)": {
			auth:        validAuth(ctrl),
			execoptions: "toml",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertString: func(t *testing.T, s string) {
				assert.Equal(t, fmt.Sprintf("{\"builds_dir\":\"/builds\",\"cache_dir\":\"/cache\",\"builds_dir_is_shared\":true,\"hostname\":\"%s\",\"stateful_env\":{\"JACAMAR_CI_AUTH_USERNAME\":\"user\",\"JACAMAR_CI_BASE_DIR\":\"/base\",\"JACAMAR_CI_BUILDS_DIR\":\"/builds\",\"JACAMAR_CI_CACHE_DIR\":\"/cache\",\"JACAMAR_CI_CONFIG_STR\":\"toml\",\"JACAMAR_CI_SCRIPT_DIR\":\"/script\"},\"driver\":{\"name\":\"Jacamar CI\",\"version\":\"\"}}", host), s)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a := &AbstractExecutor{
				Auth:        tt.auth,
				ExecOptions: tt.execoptions,
			}

			got, err := a.configJSON()

			if tt.assertString != nil {
				tt.assertString(t, got)
			}

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_buildState(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tests := map[string]executorsTests{
		"missing stateful environment variable": {
			auth: emptyAuth(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.Equal(t, "unable to identify required stateful variable JACAMAR_CI_BASE_DIR", err.Error())
			},
			assertMap: func(t *testing.T, m map[string]string) {
				assert.Equal(t, 0, len(m))
			},
		},
		"valid stateful environment": {
			auth: validAuth(ctrl),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertMap: func(t *testing.T, m map[string]string) {
				e := map[string]string{"JACAMAR_CI_AUTH_USERNAME": "user", "JACAMAR_CI_BASE_DIR": "/base", "JACAMAR_CI_BUILDS_DIR": "/builds", "JACAMAR_CI_CACHE_DIR": "/cache", "JACAMAR_CI_SCRIPT_DIR": "/script"}
				assert.Equal(t, e, m)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := buildState(tt.auth)

			if tt.assertMap != nil {
				tt.assertMap(t, got)
			}

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}
