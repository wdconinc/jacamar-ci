/*
	Add LICENSE details
*/

package authuser

import (
	"os"
	"reflect"
	"testing"
)

func createFile(t *testing.T, fileName, contents string) {
	file, err := os.Create(fileName)
	checkError(t, err)
	err = os.Chmod(fileName, 0700)
	checkError(t, err)
	_, err = file.WriteString(contents)
	checkError(t, err)
	file.Close()
}

var setuidVerificationScript = `#!/bin/bash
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
exit 1
`

func TestValidUser_validateRunAs(t *testing.T) {
	fileName := "/var/tmp/Test_validateFederated.bash"
	createFile(t, fileName, setuidVerificationScript)
	defer os.Remove(fileName)

	type args struct {
		gitlabUser string
		runAsUser  string
		script     string
		jobid      string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{"No script", args{"gitlabUser", "passTest", "", "1"}, "", true},
		{"No arguments", args{"", "", fileName, "1"}, "", true},
		{"Pass script user + verify", args{"gitlabUser", "passTest", fileName, "1"}, "passTest", false},
		{"Pass script user", args{"gitlabUser", "", fileName, "1"}, "newUser", false},
		{"Fail script", args{"badUser", "random", fileName, "1"}, "", true},
		{"Bad verifier script", args{"gitlabUser", "random", fileName, "1"}, "", true},
		{"Json error", args{"jsonError", "", fileName, "1"}, "", true},
		{"SharedGroup provided", args{"sharedGroup", "", fileName, "1"}, "newUser", false},
		{"No RunAs user", args{"norunas", "", fileName, "1"}, "norunas", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &ValidUser{
				SharedGroup: "",
			}
			got, err := v.validateRunAs(tt.args.gitlabUser, tt.args.runAsUser, tt.args.script, tt.args.jobid)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidUser.validateRunAs() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ValidUser.validateRunAs() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_runCommand(t *testing.T) {
	got, got1 := runCommand(nil)
	if got != false {
		t.Errorf("runCommand() got = %v, want %v", got, false)
	}
	if !reflect.DeepEqual(got1, []byte{}) {
		t.Errorf("runCommand() got1 = %v, want %v", got1, []byte{})
	}

}
