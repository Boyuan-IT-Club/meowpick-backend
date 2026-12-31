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

package wechatsecurity

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/config"
)

func TestTokenResponseFailureDoesNotPopulateCache(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"http", 503, "offline"}, {"invalidJSON", 200, "{"}, {"missingToken", 200, "{}"}, {"rejected", 200, `{"errcode":40013,"errmsg":"invalid appid"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			c := NewContentSecurityClient(&config.Config{WeApp: config.WeApp{AppID: "app", AppSecret: "fixture"}})
			c.tokenURL = server.URL
			c.textCheckURL = server.URL
			result, err := c.CheckText(t.Context(), TextCheckRequest{})
			if err == nil || result != nil || c.accessToken != "" {
				t.Fatalf("result=%v err=%v token cached=%v", result, err, c.accessToken != "")
			}
			if tc.name == "rejected" {
				var api *APIError
				if !errors.As(err, &api) || api.Code != 40013 || api.Error() != "wechat API error: code=40013 msg=invalid appid" {
					t.Fatalf("API error %v", err)
				}
			}
		})
	}
}
