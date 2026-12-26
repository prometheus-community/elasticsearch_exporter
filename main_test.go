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

package main

import (
	"strings"
	"testing"
)

func TestParseESURI(t *testing.T) {
	u, err := parseESURI("https://user:s3cr3t@example.com:9200")
	if err != nil {
		t.Fatalf("unexpected error for valid URI: %v", err)
	}
	if u.Host != "example.com:9200" {
		t.Fatalf("unexpected host: got %q, want %q", u.Host, "example.com:9200")
	}

	cases := []struct {
		name    string
		raw     string
		secrets []string
	}{
		{
			name:    "invalid escape in password",
			raw:     "https://username:bad_%Po_input@hostname.com:9200",
			secrets: []string{"username", "bad_%Po_input", "%Po", "hostname.com"},
		},
		{
			name:    "unencoded question mark in password",
			raw:     "https://elastic:part1?part2@hostname.com:9200",
			secrets: []string{"elastic", "part1", "part2", "hostname.com"},
		},
		{
			name:    "colon without scheme host",
			raw:     "http://elastic:changeme",
			secrets: []string{"elastic", "changeme"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := parseESURI(tc.raw)
			if err == nil {
				t.Fatalf("expected error for %q, got URL %v", tc.raw, u)
			}
			msg := err.Error()
			for _, secret := range tc.secrets {
				if strings.Contains(msg, secret) {
					t.Errorf("error message %q leaked %q", msg, secret)
				}
			}
		})
	}
}
