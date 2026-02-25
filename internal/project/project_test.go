package project

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIDFromRemoteURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want string
	}{
		{
			name: "SSH URL",
			url:  "git@github.com:user/my-app.git",
			want: "github.com_user_my-app",
		},
		{
			name: "HTTPS URL",
			url:  "https://github.com/user/my-app.git",
			want: "github.com_user_my-app",
		},
		{
			name: "SSH URL without .git",
			url:  "git@github.com:user/my-app",
			want: "github.com_user_my-app",
		},
		{
			name: "HTTPS URL without .git",
			url:  "https://github.com/user/my-app",
			want: "github.com_user_my-app",
		},
		{
			name: "SSH with custom host",
			url:  "git@github-work:company/ai-config.git",
			want: "github-work_company_ai-config",
		},
		{
			name: "GitLab SSH",
			url:  "git@gitlab.com:org/sub/repo.git",
			want: "gitlab.com_org_sub_repo",
		},
		{
			name: "HTTPS with port",
			url:  "https://git.example.com:8443/team/project.git",
			want: "git.example.com_8443_team_project",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IDFromRemoteURL(tt.url)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSanitize(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"simple", "simple"},
		{"has/slashes", "has_slashes"},
		{"has:colons", "has_colons"},
		{"has spaces", "has_spaces"},
		{"_leading_", "leading"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.want, sanitize(tt.input))
		})
	}
}
