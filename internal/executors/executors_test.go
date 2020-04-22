/*
	Add LICENSE details
*/

package executors

import (
	"fmt"
	"os"
	"testing"

	"gitlab.com/ecp-ci/hpc-executor/internal/authuser"
	"gitlab.com/ecp-ci/hpc-executor/internal/envparser"
)

func TestAbstractExecutor_configJSON(t *testing.T) {
	passingJSON := AbstractExecutor{
		Env: envparser.ExecutorEnv{},
		Valid: authuser.ValidUser{
			Username:  "tester",
			BaseDir:   "/ecp",
			BuildsDir: "/ecp/builds",
			CacheDir:  "/ecp/cache",
			ScriptDir: "/ecp/script",
		},
		Job: JobConfig{
			ExecOptions: "config",
		},
	}

	missingState := AbstractExecutor{}

	host, err := os.Hostname()
	if err != nil {
		t.Errorf("ExecutorMeta.configJSON() unable to identify hostname %v", err)
	}

	tests := []struct {
		name    string
		meta    AbstractExecutor
		want    string
		wantErr bool
	}{
		{
			name:    "Passing JSON",
			meta:    passingJSON,
			want:    fmt.Sprintf("{\"builds_dir\":\"/ecp/builds\",\"cache_dir\":\"/ecp/cache\",\"builds_dir_is_shared\":true,\"hostname\":\"%s\",\"stateful_env\":{\"HPC_EXECUTOR_AUTH_USERNAME\":\"tester\",\"HPC_EXECUTOR_BASE_DIR\":\"/ecp\",\"HPC_EXECUTOR_BUILDS_DIR\":\"/ecp/builds\",\"HPC_EXECUTOR_CACHE_DIR\":\"/ecp/cache\",\"HPC_EXECUTOR_CONFIG_STR\":\"config\",\"HPC_EXECUTOR_SCRIPT_DIR\":\"/ecp/script\"}}", host),
			wantErr: false,
		}, {
			name:    "Missing state",
			meta:    missingState,
			want:    "",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := tt.meta
			got, err := e.configJSON()
			if (err != nil) != tt.wantErr {
				t.Errorf("AbstractExecutor.configJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("AbstractExecutor.configJSON() \ngot = %v, \nwant = %v", got, tt.want)
			}
		})
	}
}
