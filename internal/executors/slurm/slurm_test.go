/*
	Add LICENSE details
*/

package slurm

import (
	"os"
	"path/filepath"
	"testing"

	"gitlab.com/ecp-ci/hpc-executor/internal/helpers/batch"
)

func Test_executor_Prepare(t *testing.T) {
	e := &executor{
		BatchSub: &batch.Submission{
			BatchCmd: "sbatch",
		},
	}

	t.Run("No sbatch", func(t *testing.T) {
		if err := e.Prepare(); (err != nil) != true {
			t.Errorf("executor.Prepare() error = %v, wantErr %v", err, true)
		}
	})
}

func Test_MockSlurm(t *testing.T) {
	curPath := os.Getenv("PATH")
	defer os.Setenv("PATH", curPath)

	wd, err := os.Getwd()
	if err != nil {
		t.Error("Test_MockSlurm, unable to identify current working dirtory.")
	}
	os.Setenv("PATH", filepath.Clean(wd+"../../../test/mocks/slurm_generic"))
}
