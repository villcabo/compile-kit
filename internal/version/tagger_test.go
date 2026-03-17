package version

import (
	"reflect"
	"testing"
)

func TestIsProd(t *testing.T) {
	tests := []struct {
		envName string
		want    bool
	}{
		{"prod", true},
		{"production", true},
		{"PROD", true},
		{"PRODUCTION", true},
		{"Prod", true},
		{"Production", true},
		{"dev", false},
		{"development", false},
		{"staging", false},
		{"qa", false},
		{"", false},
	}

	for _, tc := range tests {
		t.Run(tc.envName, func(t *testing.T) {
			got := IsProd(tc.envName)
			if got != tc.want {
				t.Errorf("IsProd(%q) = %v, want %v", tc.envName, got, tc.want)
			}
		})
	}
}

func TestGenerateTags(t *testing.T) {
	tests := []struct {
		name        string
		envName     string
		baseTag     string
		version     string
		shortCommit string
		want        []string
	}{
		{
			name:        "non-prod uses latest as base tag",
			envName:     "dev",
			baseTag:     "",
			version:     "1.2.3",
			shortCommit: "a1b2c3d",
			want:        []string{"latest", "latest-a1b2c3d"},
		},
		{
			name:        "non-prod with custom base tag",
			envName:     "staging",
			baseTag:     "staging",
			version:     "1.2.3",
			shortCommit: "a1b2c3d",
			want:        []string{"staging", "staging-a1b2c3d"},
		},
		{
			name:        "prod uses version as base tag",
			envName:     "prod",
			baseTag:     "latest",
			version:     "1.2.3",
			shortCommit: "a1b2c3d",
			want:        []string{"1.2.3", "1.2.3-a1b2c3d"},
		},
		{
			name:        "production keyword also works",
			envName:     "production",
			baseTag:     "",
			version:     "2.0.0",
			shortCommit: "f1e2d3c",
			want:        []string{"2.0.0", "2.0.0-f1e2d3c"},
		},
		{
			name:        "PROD uppercase",
			envName:     "PROD",
			baseTag:     "",
			version:     "3.1.0",
			shortCommit: "abc1234",
			want:        []string{"3.1.0", "3.1.0-abc1234"},
		},
		{
			name:        "empty shortCommit omits commit-suffixed tag (non-prod)",
			envName:     "dev",
			baseTag:     "",
			version:     "1.0.0",
			shortCommit: "",
			want:        []string{"latest"},
		},
		{
			name:        "empty shortCommit omits commit-suffixed tag (prod)",
			envName:     "prod",
			baseTag:     "",
			version:     "1.5.0",
			shortCommit: "",
			want:        []string{"1.5.0"},
		},
		{
			name:        "non-prod with explicit latest base tag",
			envName:     "qa",
			baseTag:     "latest",
			version:     "1.0.0",
			shortCommit: "deadbee",
			want:        []string{"latest", "latest-deadbee"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := GenerateTags(tc.envName, tc.baseTag, tc.version, tc.shortCommit)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("GenerateTags(%q, %q, %q, %q) = %v, want %v",
					tc.envName, tc.baseTag, tc.version, tc.shortCommit, got, tc.want)
			}
		})
	}
}
