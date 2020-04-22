/*
	Add LICENSE details
*/

package batch

import (
	"os"
	"testing"
)

func Test_waitFile(t *testing.T) {
	file := "/var/tmp/testFile.txt"
	os.Create(file)
	defer os.Remove(file)

	type args struct {
		filename string
		maxtime  string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{"no file found", args{"/random/file/123.txt", "12s"}, true},
		{"no maxtime", args{"/random/file/123.txt", "0s"}, true},
		{"file exists", args{file, "12s"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := waitFile(tt.args.filename, tt.args.maxtime); (err != nil) != tt.wantErr {
				t.Errorf("waitFile() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
