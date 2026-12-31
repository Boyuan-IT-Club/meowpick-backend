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

package errno

import (
	"errors"
	"testing"

	"github.com/Boyuan-IT-Club/go-kit/errorx"
)

func TestClientErrorCodesAndMessages(t *testing.T) {
	for _, tc := range []struct {
		registered, wire int32
		want             string
	}{
		{ErrUserNotLogin, 100000001, "user not login"},
		{ErrAuthHeaderNotFound, 106000001, "auth header not found"},
		{ErrRequestInvalid, 110000001, "invalid request parameter: keyword"},
		{ErrProposalInvalidField, 108000015, "invalid field type: keyword"},
	} {
		err := errorx.New(tc.registered, errorx.KV("field", "keyword"))
		var se errorx.StatusError
		if !errors.As(err, &se) || se.Code() != tc.wire || se.Msg() != tc.want {
			t.Errorf("code %d: got %v, want %d %q", tc.registered, err, tc.wire, tc.want)
		}
	}
}
