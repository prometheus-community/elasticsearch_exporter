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
	"path/filepath"
	"testing"
)

// A bad file must come back as an error: the /probe handler calls
// createTLSConfig on every request and must not exit the process.
func TestCreateTLSConfigBadFiles(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.pem")

	tests := []struct {
		name, ca, cert, key string
	}{
		{name: "ca file", ca: missing},
		{name: "client certificate", cert: missing, key: missing},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := createTLSConfig(tt.ca, tt.cert, tt.key, false); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
