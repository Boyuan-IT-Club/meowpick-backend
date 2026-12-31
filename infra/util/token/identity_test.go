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

package token

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/types/errno"
	"github.com/Boyuan-IT-Club/go-kit/errorx"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestAuthorizationHeader(t *testing.T) {
	for _, tc := range []struct {
		header, want string
		code         int32
	}{
		{"Bearer sample", "sample", 0}, {"sample", "sample", 0}, {"", "", errno.ErrAuthHeaderNotFound}, {"Basic sample", "", errno.ErrAuthTokenFormatInvalid}, {"Bearer a b", "", errno.ErrAuthTokenFormatInvalid},
	} {
		h := http.Header{}
		h.Set("Authorization", tc.header)
		got, err := ExtractToken(h)
		var se errorx.StatusError
		if got != tc.want || (tc.code == 0 && err != nil) || (tc.code != 0 && (!errors.As(err, &se) || se.Code() != tc.code)) {
			t.Errorf("header %q: got %q err=%v", tc.header, got, err)
		}
	}
}

func TestVerifiedAPIUserIsRequestScoped(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/", nil)
	if GetUserID(c) != "" {
		t.Fatal("unauthenticated request had identity")
	}
	SetAPIUser(c, "reviewer")
	if got := GetUserID(c); got != "reviewer" {
		t.Fatalf("identity=%q", got)
	}
}

func TestRenewalWindow(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		age  time.Duration
		want bool
	}{{time.Minute, false}, {40 * time.Minute, true}, {2 * time.Hour, true}} {
		issued := now.Add(-tc.age)
		claims := &Claims{RegisteredClaims: jwt.RegisteredClaims{IssuedAt: jwt.NewNumericDate(issued), ExpiresAt: jwt.NewNumericDate(issued.Add(time.Hour))}}
		if got := ShouldRenew(claims); got != tc.want {
			t.Errorf("age=%v renew=%v", tc.age, got)
		}
	}
}
