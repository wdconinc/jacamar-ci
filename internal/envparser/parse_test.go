/*
	Add LICENSE details
*/

package envparser

import (
	"os"
	"reflect"
	"testing"
)

func setEnv(m map[string]string) {
	for key, value := range m {
		os.Setenv(key, value)
	}
}

func unsetEnv(m map[string]string) {
	for key := range m {
		os.Unsetenv(key)
	}
}

func TestExitCodes(t *testing.T) {
	tests := []struct {
		name          string
		targetEnv     map[string]string
		wantSysExit   int
		wantBuildExit int
	}{
		{
			name:          "Missing variables",
			wantSysExit:   2,
			wantBuildExit: 1,
		}, {
			name:          "Missing build failure",
			targetEnv:     map[string]string{"SYSTEM_FAILURE_EXIT_CODE": "22"},
			wantSysExit:   22,
			wantBuildExit: 1,
		}, {
			name:          "Working environment",
			targetEnv:     map[string]string{"BUILD_FAILURE_EXIT_CODE": "11", "SYSTEM_FAILURE_EXIT_CODE": "22"},
			wantSysExit:   22,
			wantBuildExit: 11,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(tt.targetEnv)
			gotSysExit, gotBuildExit := ExitCodes()
			if gotSysExit != tt.wantSysExit {
				t.Errorf("exitCodes() gotSysExit = %v, want %v", gotSysExit, tt.wantSysExit)
			}
			if gotBuildExit != tt.wantBuildExit {
				t.Errorf("exitCodes() gotBuildExit = %v, want %v", gotBuildExit, tt.wantBuildExit)
			}
			unsetEnv(tt.targetEnv)
		})
	}
}

func TestFetcher(t *testing.T) {
	tests := []struct {
		name      string
		stateReq  bool
		targetEnv map[string]string
		want      ExecutorEnv
		wantErr   bool
	}{
		{
			name:     "Test environment",
			stateReq: true,
			targetEnv: map[string]string{
				UserEnvPrefix + "CI_CONCURRENT_PROJECT_ID": "0",
				UserEnvPrefix + "CI_PROJECT_PATH_SLUG":     "slug/test",
				UserEnvPrefix + "CI_RUNNER_SHORT_TOKEN":    "abc",
				UserEnvPrefix + "GITLAB_USER_LOGIN":        "test",
				UserEnvPrefix + "CI_COMMIT_DESCRIPTION":    "",
				UserEnvPrefix + "CI_JOB_ID":                "123",
				"TEST_PATH":                                "/usr/bin:/usr/sbin",
				UserEnvPrefix + "CI_PROJECT_VISIBILITY":    "private",
				"BUILD_FAILURE_EXIT_CODE":                  "1",
				"HPC_EXECUTOR_AUTH_USERNAME":               "tester",
				"HPC_EXECUTOR_BASE_DIR":                    "/ecp",
				"HPC_EXECUTOR_BUILDS_DIR":                  "/ecp/builds",
				"HPC_EXECUTOR_CACHE_DIR":                   "/ecp/cache",
				"HPC_EXECUTOR_SCRIPT_DIR":                  "/ecp/script",
			},
			want: ExecutorEnv{
				RequiredEnv: RequiredEnv{
					ConcurrentID:     "0",
					ProjectSlug:      "slug/test",
					RunnerShortToken: "abc",
					UserLogin:        "test",
					JobID:            "123",
				},
				StatefulEnv: StatefulEnv{
					Username:  "tester",
					BaseDir:   "/ecp",
					BuildsDir: "/ecp/builds",
					CacheDir:  "/ecp/cache",
					ScriptDir: "/ecp/script",
				},
			},
			wantErr: false,
		}, {
			name:      "Missing variables",
			stateReq:  false,
			targetEnv: map[string]string{},
			want: ExecutorEnv{
				RequiredEnv: RequiredEnv{},
			},
			wantErr: true,
		}, {
			name:     "Missing stateful",
			stateReq: true,
			targetEnv: map[string]string{
				UserEnvPrefix + "CI_CONCURRENT_PROJECT_ID": "0",
				UserEnvPrefix + "CI_PROJECT_PATH_SLUG":     "slug/test",
				UserEnvPrefix + "CI_RUNNER_SHORT_TOKEN":    "abc",
				UserEnvPrefix + "GITLAB_USER_LOGIN":        "test",
				UserEnvPrefix + "CI_COMMIT_DESCRIPTION":    "",
				UserEnvPrefix + "CI_JOB_ID":                "123",
				"TEST_PATH":                                "/usr/bin:/usr/sbin",
				UserEnvPrefix + "CI_PROJECT_VISIBILITY":    "private",
				"BUILD_FAILURE_EXIT_CODE":                  "1",
			},
			want: ExecutorEnv{
				RequiredEnv: RequiredEnv{
					ConcurrentID:     "0",
					ProjectSlug:      "slug/test",
					RunnerShortToken: "abc",
					UserLogin:        "test",
					JobID:            "123",
				},
				StatefulEnv: StatefulEnv{},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(tt.targetEnv)
			got, err := Fetcher(tt.stateReq)
			if (err != nil) != tt.wantErr {
				t.Errorf("Fetcher() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Fetcher() = %v, want %v", got, tt.want)
			}
			unsetEnv(tt.targetEnv)
		})
	}
}

func TestRequiredEnv_keyVarMapping(t *testing.T) {
	type args struct {
		env map[string]string
	}
	tests := []struct {
		name    string
		args    args
		want    RequiredEnv
		wantErr bool
	}{
		{
			name: "Missing variables",
			args: args{
				env: map[string]string{},
			},
			want:    RequiredEnv{},
			wantErr: true,
		}, {
			name: "All variables",
			args: args{
				env: map[string]string{
					UserEnvPrefix + "CI_CONCURRENT_PROJECT_ID": "0",
					UserEnvPrefix + "CI_PROJECT_PATH_SLUG":     "slug/test",
					UserEnvPrefix + "CI_RUNNER_SHORT_TOKEN":    "abc",
					UserEnvPrefix + "GITLAB_USER_LOGIN":        "test",
					UserEnvPrefix + "CI_JOB_ID":                "123",
				},
			},
			want: RequiredEnv{
				ConcurrentID:     "0",
				ProjectSlug:      "slug/test",
				RunnerShortToken: "abc",
				UserLogin:        "test",
				JobID:            "123",
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &RequiredEnv{}
			if err := r.keyVarMapping(tt.args.env); (err != nil) != tt.wantErr {
				t.Errorf("RequiredEnv.keyVarMapping() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(*r, tt.want) {
				t.Errorf("keyVarMapping() = %v, want %v", r, tt.want)
			}
		})
	}
}
