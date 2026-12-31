// Copyright 2026 Boyuan-IT-Club
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package apikey

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestKeyJSONOmitsDigest(t *testing.T) {
	key := Key{Name: "review", Hash: Digest("fixture"), Scopes: []string{Read}}
	data, err := json.Marshal(key)
	if err != nil {
		t.Fatal(err)
	}
	if key.Hash == "" || strings.Contains(string(data), key.Hash) || strings.Contains(string(data), "keyHash") || !strings.Contains(string(data), `"name":"review"`) {
		t.Fatalf("unexpected key JSON %s", data)
	}
}

func TestOpenNeedsDatabaseAndURI(t *testing.T) {
	for _, tc := range []struct{ uri, db string }{{"", "test"}, {"invalid", ""}, {"invalid", "test"}} {
		if s, err := Open(t.Context(), tc.uri, tc.db); s != nil || err == nil {
			t.Fatalf("Open(%q,%q)=%v,%v", tc.uri, tc.db, s, err)
		}
	}
}
