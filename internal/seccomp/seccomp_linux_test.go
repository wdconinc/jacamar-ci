package seccomp

import (
	"errors"
	"os/exec"
	"syscall"
	"testing"

	libseccomp "github.com/seccomp/libseccomp-golang"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
)

// Successful creation and application of filters will remain part of integration testing
// found in test/pavilion/container/tests/seccomp.yaml. Focus here should be on ensuring
// errors are handled as expected.

func TestFactory_Establish(t *testing.T) {
	type fields struct {
		Stage string
		Opt   configure.Options
		Usr   authuser.UserContext
	}
	tests := map[string]struct {
		fields      fields
		assertError func(*testing.T, error)
	}{
		"seccomp disabled": {
			fields: fields{
				Opt: configure.Options{
					Auth: configure.Auth{
						Seccomp: configure.Seccomp{
							Disabled: true,
						},
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"no downscope": {
			fields: fields{
				Opt: configure.Options{
					Auth: configure.Auth{
						Downscope: "none",
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"invalid systemcall": {
			fields: fields{
				Opt: configure.Options{
					Auth: configure.Auth{
						Downscope: "setuid",
						Seccomp: configure.Seccomp{
							BlockCalls: []string{"notASystemCall"},
						},
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "could not resolve name to syscall: \"notASystemCall\"")
			},
		},
		"block valid (unused) systemcall": {
			fields: fields{
				Opt: configure.Options{
					Auth: configure.Auth{
						Downscope: "none",
						Seccomp: configure.Seccomp{
							BlockCalls: []string{"settimeofday"},
						},
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"plugin error": {
			fields: fields{
				Opt: configure.Options{
					Auth: configure.Auth{
						Downscope: "none",
						Seccomp: configure.Seccomp{
							FFEnablePlugin: true,
							FilterPlugin:   t.TempDir() + "/plugin.so",
						},
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			f := Factory{
				Stage: tt.fields.Stage,
				Opt:   tt.fields.Opt,
				Usr:   tt.fields.Usr,
			}
			err := f.Establish()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}

	t.Run("pluginErr (panic) encountered", func(t *testing.T) {
		pluginErr = errors.New("plugin panic encountered")

		f := Factory{
			Opt: configure.Options{
				Auth: configure.Auth{
					Downscope: "none",
					Seccomp: configure.Seccomp{
						BlockCalls: []string{"settimeofday"},
					},
				},
			},
		}

		err := f.Establish()

		assert.EqualError(t, err, pluginErr.Error())
	})
}

func Test_config_enable(t *testing.T) {
	t.Run("invalid default action", func(t *testing.T) {
		err := config{
			defaultAction: libseccomp.ActInvalid,
		}.enable()
		assert.Error(t, err)
	})
}

func Test_config_applyRules(t *testing.T) {
	invalidConFilter, _ := libseccomp.NewFilter(libseccomp.ActAllow)
	validConFilter, _ := libseccomp.NewFilter(libseccomp.ActAllow)

	tests := map[string]struct {
		c            config
		filter       *libseccomp.ScmpFilter
		assertFilter func(*testing.T, *libseccomp.ScmpFilter)
		assertError  func(*testing.T, error)
	}{
		"no rules defined": {
			c: config{},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"avoid default action config": {
			c: config{
				defaultAction: libseccomp.ActAllow,
				rules: []rule{
					rule{
						callName: "mkdir",
						action:   libseccomp.ActAllow,
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"invalid conditional compare": {
			c: config{
				defaultAction: libseccomp.ActAllow,
				rules: []rule{
					rule{
						callName: "setuid",
						action:   blockAct,
						conditions: []condition{
							condition{
								compare: libseccomp.CompareInvalid,
								arg:     0,
								val:     uint64(1),
							},
						},
					},
				},
			},
			filter: invalidConFilter,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"valid conditional and rule": {
			c: config{
				defaultAction: libseccomp.ActAllow,
				rules: []rule{
					rule{
						callName: "mkdir",
						action:   blockAct,
					},
					rule{
						callName: "ioctl",
						action:   blockAct,
						conditions: []condition{
							condition{
								compare: libseccomp.CompareEqual,
								arg:     1,
								val:     syscall.TIOCSTI,
							},
						},
					},
				},
			},
			filter: validConFilter,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertFilter: func(t *testing.T, f *libseccomp.ScmpFilter) {
				assert.NotNil(t, f)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := tt.c.applyRules(tt.filter)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertFilter != nil {
				tt.assertFilter(t, tt.filter)
			}
		})
	}
}

func Test_config_applyPlugin(t *testing.T) {
	versionSO := t.TempDir() + "/ver.so"
	cmd := exec.Command("go", []string{
		"build",
		"-trimpath",
		"-buildmode=plugin",
		"-o",
		versionSO,
		"../../test/pavilion/shared/scripts/seccomp/panic.go",
	}...)
	_, err := cmd.CombinedOutput()
	assert.Nil(t, err, "plugin build")

	panicSO := t.TempDir() + "/ver.so"
	cmd = exec.Command("go", []string{
		"build",
		"-buildmode=plugin",
		"-o",
		panicSO,
		"../../test/pavilion/shared/scripts/seccomp/panic.go",
	}...)
	_, err = cmd.CombinedOutput()
	assert.Nil(t, err, "plugin build")

	lookupSO := t.TempDir() + "/lookup.so"
	cmd = exec.Command("go", []string{
		"build",
		"-buildmode=plugin",
		"-o",
		lookupSO,
		"../../test/pavilion/shared/scripts/seccomp/lookup.go",
	}...)
	_, err = cmd.CombinedOutput()
	assert.Nil(t, err, "plugin build")

	symSO := t.TempDir() + "/sym.so"
	cmd = exec.Command("go", []string{
		"build",
		"-buildmode=plugin",
		"-o",
		symSO,
		"../../test/pavilion/shared/scripts/seccomp/symbol.go",
	}...)
	_, err = cmd.CombinedOutput()
	assert.Nil(t, err, "plugin build")

	type fields struct {
		pluginFile string
		stage      string
	}
	tests := map[string]struct {
		fields          fields
		filter          *libseccomp.ScmpFilter
		assertPluginErr func(*testing.T, error)
		assertError     func(*testing.T, error)
	}{
		"no plugin file defined": {
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"unable to locate file": {
			fields: fields{
				pluginFile: t.TempDir() + "/no.plugin",
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"built with different version of GO": {
			fields: fields{
				pluginFile: versionSO,
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
				if err != nil {
					assert.Contains(t, err.Error(), "plugin was built with a different version of package")
				}
			},
		},
		"lookup error": {
			fields: fields{
				pluginFile: lookupSO,
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
				if err != nil {
					assert.Contains(t, err.Error(), "plugin: symbol SeccompExpansion not found in plugin")
				}
			},
		},
		"symbol error": {
			fields: fields{
				pluginFile: symSO,
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
				if err != nil {
					assert.Contains(t, err.Error(), "unable to locate 'SeccompExpansion(*libseccomp.ScmpFilter, string) error'")
				}
			},
		},
		"panic plugin": {
			fields: fields{
				pluginFile: panicSO,
			},
			assertPluginErr: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			c := config{
				pluginFile: tt.fields.pluginFile,
				stage:      tt.fields.stage,
			}

			err = c.applyPlugin(tt.filter)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertPluginErr != nil {
				tt.assertPluginErr(t, pluginErr)
			}
		})
	}
}
