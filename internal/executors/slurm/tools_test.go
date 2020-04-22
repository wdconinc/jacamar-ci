/*
	Add LICENSE details
*/

package slurm

import (
	"testing"
)

func Test_sacctState(t *testing.T) {
	type args struct {
		out string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{"Multi-line", args{
			out: `   TIMEOUT
 	CANCELLED`}, "TIMEOUT"},
		{"Single-line", args{out: "COMPLETED"}, "COMPLETED"},
		{"EMPTY", args{out: ""}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sacctState(tt.args.out); got != tt.want {
				t.Errorf("sacctState() = %v, want %v", got, tt.want)
			}
		})
	}
}
