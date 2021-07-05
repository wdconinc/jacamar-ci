package basic

import (
	"context"
	"os"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"

	"gitlab.com/ecp-ci/jacamar-ci/internal/augmenter"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_authuser"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_command"
)

// basicTests are as the name of the package implies since there is
// little done to influence the provided job script/commands. However,
// we still need to verify expected functionality at all time.
type basicTests struct {
	src  string
	dest string
	dir  string

	auth    *mock_authuser.MockAuthorized
	cfgAuth configure.Auth
	cmdr    *mock_command.MockCommander
	env     envparser.ExecutorEnv
	msg     logging.Messenger

	assertError  func(*testing.T, error)
	assertRules  func(*testing.T, *augmenter.Rules)
	assertString func(*testing.T, string)
}

func TestNewMechanism(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	stdin := "stdin"
	script := "script"

	mCmdr := mock_command.NewMockCommander(ctrl)
	mCmdr.EXPECT().PipeOutput(stdin + " " + script).Return(nil).Times(1)
	mCmdr.EXPECT().PipeOutput(stdin).Return(nil).Times(1)
	mCmdr.EXPECT().ReturnOutput(stdin+" "+script).Return("out", nil).Times(1)
	mCmdr.EXPECT().ReturnOutput(stdin).Return("out", nil).Times(1)
	mCmdr.EXPECT().CommandDir(stdin).Times(1)
	mCmdr.EXPECT().SigtermReceived().Return(false).AnyTimes()
	mCmdr.EXPECT().PipeOutput(script).Return(nil).Times(1)
	mCmdr.EXPECT().ModifyCmd("/bin/bash", []string{"--noprofile"}).Times(1)

	mAuth := mock_authuser.NewMockAuthorized(ctrl)
	mAuth.EXPECT().CIUser().Return(authuser.UserContext{
		BuildsDir: "/builds/dir",
		CacheDir:  "/cache/dir",
	}).AnyTimes()

	t.Run("verify no alterations made by basic implementation of runner interface", func(t *testing.T) {
		r := NewMechanism(mCmdr, mAuth)

		// We are going to ignore returns and just rely on
		// the expectations of the MockCommander.
		_ = r.JobScriptOutput(script, stdin)
		_ = r.JobScriptOutput(script)
		_, _ = r.JobScriptReturn(script, stdin)
		_ = r.PipeOutput(stdin)
		_, _ = r.ReturnOutput(stdin)
		r.CommandDir(stdin)
		r.SigtermReceived()
		r.ModifyCmd("/bin/bash", "--noprofile")
		assert.Equal(t, "/builds/dir", r.BuildsDir())
		assert.Equal(t, "/cache/dir", r.CacheDir())
	})

	ctx := context.Background()

	sigCmd := mock_command.NewMockCommander(ctrl)
	sigCmd.EXPECT().SigtermReceived().Return(true).Times(2)
	sigCmd.EXPECT().RequestContext().Return(ctx)

	t.Run("verify SIGTERM prevents future job scripts", func(t *testing.T) {
		r := NewMechanism(sigCmd, mAuth)

		err := r.JobScriptOutput(script, stdin)
		assert.NoError(t, err)

		_, err = r.JobScriptReturn(script, stdin)
		assert.NoError(t, err)

		got := r.RequestContext()
		assert.Equal(t, ctx, got)
	})
}

func Test_mechanism_TransferScript(t *testing.T) {
	os.Setenv("TRUSTED_CI_JOB_TOKEN", "T0k3n")
	defer os.Unsetenv("TRUSTED_CI_JOB_TOKEN")

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	m := mock_command.NewMockCommander(ctrl)
	m.EXPECT().AppendEnv([]string{
		"JACAMAR_SCRIPT_CONTENTS_0=IyEvdXNyL2Jpbi9lbnYgYmFzaAoKc2V0IC1lbyBwaXBlZmFpbApzZXQgK28gbm9jbG9iYmVyCjogfCBldmFsICQnZWNobyAiUnVubmluZyBqb2Igc2NyaXB0Li4uIlxuJwpleGl0IDAK",
	}).Times(2)

	tests := map[string]basicTests{
		"bad file path (src) provided": {
			src:  "/not/a/valid/file.bash",
			dest: "prepare_script",
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/var/tmp",
				},
			},
			cfgAuth: configure.Auth{
				MaxEnvChars: 1000,
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "open /not/a/valid/file.bash: no such file or directory")
			},
		},
		"basic prepare_script provided and transferred to environment": {
			src:  "../../../test/testdata/jobscript.bash",
			dest: "prepare_script",
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir: "/var/tmp",
				},
			},
			cfgAuth: configure.Auth{
				MaxEnvChars: 1000,
			},
			cmdr: m,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"broker requirments identified": {
			src:  "../../../test/testdata/jobscript.bash",
			dest: "prepare_script",
			env: envparser.ExecutorEnv{
				StatefulEnv: envparser.StatefulEnv{
					BuildsDir:   "/var/tmp",
					BrokerToken: "e258d248fda94c63753607f7c4494ee0fcbe92f1a76bfdac795c9d84101eb317",
				},
				RequiredEnv: envparser.RequiredEnv{
					ServerURL: "https://gitlab.example.gov/",
				},
			},
			cfgAuth: configure.Auth{
				MaxEnvChars: 1000,
				Broker: configure.Broker{
					URL: "https://gitlab.example.gov",
				},
			},
			cmdr: m,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			m := mechanism{
				cmdr: tt.cmdr,
			}
			err := m.TransferScript(tt.src, tt.dest, tt.env, tt.cfgAuth)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_brokerRules(t *testing.T) {
	tests := map[string]basicTests{
		"invalid trusted URL identified": {
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					ServerURL: "://example.com",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to parse trusted server URL: parse \"://example.com\": missing protocol scheme")
			},
		},
		"invalid target URL identified": {
			cfgAuth: configure.Auth{
				Broker: configure.Broker{
					URL: "://example.com",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to parse configured target URL: parse \"://example.com\": missing protocol scheme")
			},
		},
		"URL schemes do not match": {
			cfgAuth: configure.Auth{
				Broker: configure.Broker{
					URL: "http://broker.example.com",
				},
			},
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					ServerURL: "https://gitlab.example.com",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "URL schemes for configured target (http://broker.example.com) does not match trusted (https://gitlab.example.com)")
			},
		},
		"correctly configured broker rules": {
			cfgAuth: configure.Auth{
				Broker: configure.Broker{
					URL: "https://broker.example.com",
				},
			},
			env: envparser.ExecutorEnv{
				RequiredEnv: envparser.RequiredEnv{
					ServerURL: "https://gitlab.example.com",
				},
				StatefulEnv: envparser.StatefulEnv{
					BrokerToken: "BrokerToken",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertRules: func(t *testing.T, rules *augmenter.Rules) {
				if rules == nil {
					assert.NotNil(t, rules)
					return
				}
				assert.Equal(t,
					augmenter.Rules{
						TrustedHost:     "gitlab.example.com",
						TargetHost:      "broker.example.com",
						TrustedJobToken: "TestToken",
						TargetJobToken:  "BrokerToken",
					},
					*rules,
				)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			os.Setenv("TRUSTED_CI_JOB_TOKEN", "TestToken")
			rules := &augmenter.Rules{}

			err := brokerRules(rules, tt.env, tt.cfgAuth)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertRules != nil {
				tt.assertRules(t, rules)
			}
		})
	}
}
