package cobalt

import (
	"io/ioutil"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_createFiles(t *testing.T) {
	tests := map[string]cobaltTests{
		"create files": {
			files: []string{"/tmp/file1", "/tmp/file2"},
			assertSlice: func(t *testing.T, s []string) {
				for _, f := range s {
					info, err := os.Stat(f)
					assert.NoError(t, err, "unable to state file")
					assert.Equal(t, "-rwx------", info.Mode().String())
				}
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			createFiles(tt.files)

			if tt.assertSlice != nil {
				tt.assertSlice(t, tt.files)
			}
		})

		for _, f := range tt.files {
			os.Remove(f)
		}
	}
}

func Test_qsubJobID(t *testing.T) {
	type args struct {
		out string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{"JobID only", args{"1234"}, "1234", false},
		{"Invalid JobID", args{"abc"}, "", true},
		{"Build queue", args{"Job routed to queue \"build\".\n5678"}, "5678", false},
		{"Empty string", args{""}, "", true},
		{"Return", args{"90\n"}, "90", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := qsubJobID(tt.args.out)
			if (err != nil) != tt.wantErr {
				t.Errorf("qsubJobID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("qsubJobID() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_exitStatus(t *testing.T) {
	tests := map[string]cobaltTests{
		"no log specified": {
			log: "",
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"invalid file specified": {
			log: "/not/a/file",
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"terminated job in CobaltLog": {
			log: "/tmp/cobaltlog",
			assertError: func(t *testing.T, err error) {
				assert.Equal(t, "unable to find successful exit code in CobaltLog", err.Error())
			},
			prepare: func(t *testing.T, s string) {
				f, _ := os.OpenFile(s, os.O_APPEND|os.O_WRONLY, os.ModeAppend)
				f.WriteString(`Jobid: 456
qsub -A account test.bash
Thu Jan 1 12:00:00 2020 +0000 (UTC) submitted with cwd set to: /some/dir
jobid 456 submitted from terminal /dev/pts/0
Thu Jan 1 12:00:00 2020 +0000 (UTC) Info: maximum execution time exceeded; initiating job termination`)
				f.Close()
			},
		},
		"successful job in CobaltLog": {
			log: "/tmp/cobaltlog",
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			prepare: func(t *testing.T, s string) {
				f, _ := os.OpenFile(s, os.O_APPEND|os.O_WRONLY, os.ModeAppend)
				f.WriteString(`Jobid: 123
qsub -A account test.bash
Thu Jan 1 12:00:00 2020 +0000 (UTC) submitted with cwd set to: /some/dir
jobid 123 submitted from terminal /dev/pts/0
Thu Jan 1 12:00:00 2020 +0000 (UTC) Info: task completed normally with an exit code of 0; initiating job cleanup and removal`)
				f.Close()
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.log != "" && tt.log != "/not/a/file" {
				file, err := ioutil.TempFile("/tmp", "cobaltlog")
				assert.NoError(t, err, "failed to create test CobaltLog file")
				tt.log = file.Name()
				//defer os.Remove(tt.log)
			}

			if tt.prepare != nil {
				tt.prepare(t, tt.log)
			}

			_, err := exitStatus(tt.log)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}
