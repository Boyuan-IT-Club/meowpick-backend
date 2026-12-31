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

package openid

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type sessionTransport func(*http.Request) (*http.Response, error)

func (f sessionTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestWeChatSession(t *testing.T) {
	// http.Get uses the process default client. Keep these subtests serial.
	original := http.DefaultClient
	t.Cleanup(func() { http.DefaultClient = original })
	for _, tc := range []struct{ name, body, want string }{
		{"success", `{"openid":"u","session_key":"private"}`, "u"},
		{"rejected", `{"openid":"u","errcode":40029}`, ""},
		{"malformed", "{", ""}, {"offline", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			http.DefaultClient = &http.Client{Transport: sessionTransport(func(r *http.Request) (*http.Response, error) {
				called = true
				q := r.URL.Query()
				if r.Method != "GET" || r.URL.Scheme != "https" || r.URL.Host != "api.weixin.qq.com" || r.URL.Path != "/sns/jscode2session" || q.Get("appid") != "app" || q.Get("secret") != "a&b" || q.Get("js_code") != "a+b" || q.Get("grant_type") != "authorization_code" {
					t.Fatalf("unexpected session request %s", r.URL)
				}
				if tc.body == "" {
					return nil, errors.New("offline")
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}
			if got := GetWeChatOpenID("app", "a&b", "a+b"); !called || got != tc.want {
				t.Errorf("called=%v openid=%q, want %q", called, got, tc.want)
			}
		})
	}
}
