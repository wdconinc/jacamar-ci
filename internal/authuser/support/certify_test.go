package support_test

import (
	"testing"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser/support"
)

func TestCheckUserName(t *testing.T) {
	tests := map[string]struct {
		username string
		wantErr  bool
	}{
		"empty": {
			username: "",
			wantErr:  false,
		},
		"greater than 32 character": {
			username: "abcdefghijklmnopqrstuvwxyz7890123",
			wantErr:  true,
		},
		"alphanumeric": {
			username: "user123",
			wantErr:  false,
		},
		"underscore in middle": {
			username: "user_name01",
			wantErr:  false,
		},
		"space in middle": {
			username: "user name01",
			wantErr:  true,
		},
		"bash command": {
			username: "$(env)",
			wantErr:  true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if err := support.CheckUsername(tt.username); (err != nil) != tt.wantErr {
				t.Errorf("CheckUsername() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
