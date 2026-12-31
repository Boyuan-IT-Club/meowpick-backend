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

package handler

import (
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/application/dto"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/types/errno"
	"github.com/gin-gonic/gin"
)

func TestInvalidRequestStopsBeforeDispatch(t *testing.T) {
	for name, handler := range map[string]gin.HandlerFunc{
		"SignIn":            SignIn,
		"GrantAdmin":        GrantAdmin,
		"ListChangeLogs":    ListChangeLogs,
		"CreateComment":     CreateComment,
		"GetMyComments":     GetMyComments,
		"ListCourses":       ListCourses,
		"ToggleLike":        ToggleLike,
		"CreateProposal":    CreateProposal,
		"ResubmitProposal":  ResubmitProposal,
		"ApproveProposal":   ApproveProposal,
		"RevokeProposal":    RevokeProposal,
		"RejectProposal":    RejectProposal,
		"UpdateProposal":    UpdateProposal,
		"CreateTeacher":     CreateTeacher,
		"UpdateUserProfile": UpdateUserProfile,
	} {
		t.Run(name, func(t *testing.T) { assertRequestInvalid(t, handler, "POST", "/", `{"missing":}`) })
	}
	for name, handler := range map[string]gin.HandlerFunc{
		"search": GetSearchSuggestions, "comments": ListCourseComments, "proposalFields": GetProposalFieldSuggestions,
	} {
		t.Run(name, func(t *testing.T) { assertRequestInvalid(t, handler, "GET", "/", "") })
	}
}

func assertRequestInvalid(t *testing.T, handler gin.HandlerFunc, method, path, body string) {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, path, strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	handler(c)
	var result struct {
		Code int
		Msg  string
		Data json.RawMessage
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != 200 || result.Code != errno.ErrRequestInvalid || result.Msg == "" || string(result.Data) != "null" {
		t.Fatalf("status=%d body=%s err=%v", w.Code, w.Body, err)
	}
}

func TestResponsePreservesZeroValues(t *testing.T) {
	type Inner struct {
		Count  int  `json:"count,omitempty"`
		Active bool `json:"active"`
	}
	resp := struct {
		Code  int
		Msg   string
		Count int `json:"count"`
		*Inner
		Extra  Inner  `json:"extra"`
		Hidden string `json:"-"`
	}{Msg: dto.Success().Msg, Count: 3, Hidden: "private"}
	want := map[string]any{"code": int64(0), "msg": "success", "data": map[string]any{"count": 3, "active": false, "extra": Inner{}}}
	if got := makeResponse(&resp); !reflect.DeepEqual(got, want) {
		t.Fatalf("response=%#v", got)
	}
}
