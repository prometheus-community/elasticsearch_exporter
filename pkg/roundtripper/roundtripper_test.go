// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package roundtripper

import (
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

type captureTransport struct {
	req *http.Request
}

func (c *captureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	c.req = req
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: req}, nil
}

func setupAWSEnv(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(dir, "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "credentials"))
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_DEFAULT_REGION", "")
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIDEXAMPLE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")
	t.Setenv("AWS_SESSION_TOKEN", "")
}

func TestAWSSigningTransportRegion(t *testing.T) {
	tests := []struct {
		name      string
		envRegion string
		region    string
		want      string
	}{
		{name: "explicit region", envRegion: "eu-west-1", region: "us-east-2", want: "/us-east-2/es/aws4_request"},
		{name: "region from environment", envRegion: "eu-west-1", region: "", want: "/eu-west-1/es/aws4_request"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupAWSEnv(t)
			t.Setenv("AWS_REGION", tt.envRegion)

			capture := &captureTransport{}
			rt, err := NewAWSSigningTransport(capture, tt.region, "", slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatalf("NewAWSSigningTransport: %v", err)
			}
			req, err := http.NewRequest(http.MethodGet, "http://localhost:9200/", nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := rt.RoundTrip(req); err != nil {
				t.Fatalf("RoundTrip: %v", err)
			}
			auth := capture.req.Header.Get("Authorization")
			if !strings.Contains(auth, tt.want) {
				t.Fatalf("expected credential scope %q in Authorization header, got %q", tt.want, auth)
			}
		})
	}
}
