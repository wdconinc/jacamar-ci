package overrides

import "testing"

func Test_gitRemoveToken(t *testing.T) {
	tests := map[string]struct {
		s    string
		want string
	}{
		"receive generic https url": {
			s:    "https://gitlab-ci-token:ciJobToken@gitlab.example.com/user/scratch-space.git",
			want: "https://gitlab.example.com/user/scratch-space.git",
		},
		"receive generic http url": {
			s:    "http://gitlab-ci-token:ciJobToken@gitlab.example.com/user/scratch-space.git",
			want: "http://gitlab.example.com/user/scratch-space.git",
		},
		"job token has already been removed": {
			s:    "http://gitlab-ci-token@gitlab.example.com/user/scratch-space.git",
			want: "http://gitlab.example.com/user/scratch-space.git",
		},
		"unknown url w/creds encountered": {
			s:    "http://bot:test@gitlab.example.com/user/scratch-space.git",
			want: "http://bot:test@gitlab.example.com/user/scratch-space.git",
		},
		"missing schema": {
			s:    "gitlab-ci-token:ciJobToken@gitlab.example.com/user/scratch-space.git",
			want: "gitlab.example.com/user/scratch-space.git",
		},
		"no credentials": {
			s:    "https://gitlab.example.com/user/ci-scratch-space.git",
			want: "https://gitlab.example.com/user/ci-scratch-space.git",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := gitRemoveToken(tt.s); got != tt.want {
				t.Errorf("gitRemoveToken() = %v, want %v", got, tt.want)
			}
		})
	}
}
