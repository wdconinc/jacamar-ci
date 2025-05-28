package overrides

import (
	"testing"
)

func Test_artifactsExportToken(t *testing.T) {
	tests := map[string]struct {
		s    string
		want string
	}{
		"upload command": {
			s:    `gitlab-runner artifacts-uploader --url $\'https://gitlab.example.com/\' --token ciJobToken --id 12`,
			want: `gitlab-runner artifacts-uploader --url $\'https://gitlab.example.com/\' --id 12`,
		},
		"downloader command": {
			s:    `gitlab-runner artifacts-downloader --token ciJobToken`,
			want: `gitlab-runner artifacts-downloader`,
		},
		"old upload command": {
			s:    `$\'gitlab-runner\' "artifacts-uploader" "--url" "https://gitlab.example.com/" "--token" "ciJobToken" "--id" "12"`,
			want: `$\'gitlab-runner\' "artifacts-uploader" "--url" "https://gitlab.example.com/" "--id" "12"`,
		},
		"old downloader command": {
			s:    `$\'gitlab-runner\' "artifacts-downloader" "--token" "ciJobToken"`,
			want: `$\'gitlab-runner\' "artifacts-downloader"`,
		},
		"old uploader command, no token": {
			s:    `$\'gitlab-runner\' "artifacts-uploader" "--url" "https://gitlab.example.com/" "--id" "12"`,
			want: `$\'gitlab-runner\' "artifacts-uploader" "--url" "https://gitlab.example.com/" "--id" "12"`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := artifactsExportToken(tt.s); got != tt.want {
				t.Errorf("artifactsExportToken() = %v, want %v", got, tt.want)
			}
		})
	}
}
