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

package router

import (
	"net/http/httptest"
	"testing"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/apikey"
	"github.com/gin-gonic/gin"
)

func TestProposalRouteScopes(t *testing.T) {
	for _, tc := range []struct{ method, path, want string }{
		{"GET", "/api/proposal/pending", apikey.Read}, {"GET", "/api/changelog/proposal/grouped", apikey.Read},
		{"POST", "/api/proposal/:proposalId/revoke", apikey.Review}, {"POST", "/api/proposal/:proposalId/delete", apikey.Delete},
		{"GET", "/api/proposal/:proposalId/delete", ""}, {"POST", "/api/comment/add", ""},
	} {
		if got := scopeFor(tc.method, tc.path); got != tc.want {
			t.Errorf("%s %s scope=%q want %q", tc.method, tc.path, got, tc.want)
		}
	}
}

func TestExchangeDisabledWithoutAPISecret(t *testing.T) {
	t.Setenv("MEOWPICK_API_JWT_SECRET", "")
	r := gin.New()
	installKeys(r)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("POST", "/api/auth/token", nil))
	if w.Code != 404 {
		t.Fatalf("status=%d", w.Code)
	}
}
