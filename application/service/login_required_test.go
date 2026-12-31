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

package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/application/dto"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/types/consts"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/types/errno"
	"github.com/Boyuan-IT-Club/go-kit/errorx"
)

func checkLogin(t *testing.T, empty bool, err error) {
	t.Helper()
	var se errorx.StatusError
	if !empty || !errors.As(err, &se) || se.Code() != errno.ErrUserNotLogin {
		t.Fatalf("empty response=%v, error=%v, want nil response and ErrUserNotLogin", empty, err)
	}
}

// Leave repositories unset so any access before authentication also fails.
func TestLoginRequired(t *testing.T) {
	for _, tc := range []struct {
		name string
		ctx  context.Context
	}{
		{"missing", t.Context()}, {"empty", context.WithValue(t.Context(), consts.CtxUserID, "")}, {"wrongType", context.WithValue(t.Context(), consts.CtxUserID, 42)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := tc.ctx
			t.Run("IsAdmin", func(t *testing.T) { resp, err := new(AuthService).IsAdmin(ctx); checkLogin(t, resp == nil, err) })
			t.Run("GrantAdmin", func(t *testing.T) {
				resp, err := new(AuthService).GrantAdmin(ctx, &dto.GrantAdminReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("CreateComment", func(t *testing.T) {
				resp, err := new(CommentService).CreateComment(ctx, &dto.CreateCommentReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("DeleteComment", func(t *testing.T) {
				resp, err := new(CommentService).DeleteComment(ctx, &dto.DeleteCommentReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("GetTotalCommentsCount", func(t *testing.T) {
				resp, err := new(CommentService).GetTotalCommentsCount(ctx)
				checkLogin(t, resp == nil, err)
			})
			t.Run("GetMyComments", func(t *testing.T) {
				resp, err := new(CommentService).GetMyComments(ctx, &dto.GetMyCommentsReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("GetCourseComments", func(t *testing.T) {
				resp, err := new(CommentService).GetCourseComments(ctx, &dto.ListCourseCommentsReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("ListCourses", func(t *testing.T) {
				resp, err := new(CourseService).ListCourses(ctx, &dto.ListCoursesReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("GetCourse", func(t *testing.T) {
				resp, err := new(CourseService).GetCourse(ctx, &dto.GetCourseReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("GetDepartments", func(t *testing.T) {
				resp, err := new(CourseService).GetDepartments(ctx, &dto.GetCourseDepartmentsReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("GetCategories", func(t *testing.T) {
				resp, err := new(CourseService).GetCategories(ctx, &dto.GetCourseCategoriesReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("GetCampuses", func(t *testing.T) {
				resp, err := new(CourseService).GetCampuses(ctx, &dto.GetCourseCampusesReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("ToggleLike", func(t *testing.T) {
				resp, err := new(LikeService).ToggleLike(ctx, &dto.ToggleLikeReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("CreateProposal", func(t *testing.T) {
				resp, err := new(ProposalService).CreateProposal(ctx, &dto.CreateProposalReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("ResubmitProposal", func(t *testing.T) {
				resp, err := new(ProposalService).ResubmitProposal(ctx, &dto.ResubmitProposalReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("ListProposals", func(t *testing.T) {
				resp, err := new(ProposalService).ListProposals(ctx, &dto.ListProposalReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("ListPendingProposals", func(t *testing.T) {
				resp, err := new(ProposalService).ListPendingProposals(ctx, &dto.PageParam{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("SuggestProposals", func(t *testing.T) {
				resp, err := new(ProposalService).SuggestProposals(ctx, &dto.SuggestProposalReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("GetProposal", func(t *testing.T) {
				resp, err := new(ProposalService).GetProposal(ctx, &dto.GetProposalReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("DeleteProposal", func(t *testing.T) {
				resp, err := new(ProposalService).DeleteProposal(ctx, &dto.DeleteProposalReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("UpdateProposal", func(t *testing.T) {
				resp, err := new(ProposalService).UpdateProposal(ctx, &dto.UpdateProposalReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("GetProposalFieldSuggestions", func(t *testing.T) {
				resp, err := new(ProposalService).GetProposalFieldSuggestions(ctx, &dto.GetProposalFieldSuggestionsReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("GetMyProposals", func(t *testing.T) {
				resp, err := new(ProposalService).GetMyProposals(ctx, &dto.GetMyProposalsReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("ApproveProposal", func(t *testing.T) {
				resp, err := new(ProposalService).ApproveProposal(ctx, &dto.ToggleProposalReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("RevokeProposal", func(t *testing.T) {
				resp, err := new(ProposalService).RevokeProposal(ctx, &dto.RevokeProposalReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("RejectProposal", func(t *testing.T) {
				resp, err := new(ProposalService).RejectProposal(ctx, &dto.RejectProposalReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("CreateTeacher", func(t *testing.T) {
				resp, err := new(TeacherService).CreateTeacher(ctx, &dto.CreateTeacherReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("GetTeacherSuggestions", func(t *testing.T) {
				resp, err := new(TeacherService).GetTeacherSuggestions(ctx, &dto.GetTeacherSuggestionsReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("ListChangeLogs", func(t *testing.T) {
				resp, err := new(ChangeLogService).ListChangeLogs(ctx, &dto.ListChangeLogsReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("CreateChangeLog", func(t *testing.T) {
				resp, err := new(ChangeLogService).CreateChangeLog(ctx, &dto.CreateChangeLogReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("ListProposalLogsGrouped", func(t *testing.T) {
				resp, err := new(ChangeLogService).ListProposalLogsGrouped(ctx, &dto.ListProposalLogsGroupedReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("ListProposalLogsTimeline", func(t *testing.T) {
				resp, err := new(ChangeLogService).ListProposalLogsTimeline(ctx, &dto.ListProposalLogsTimelineReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("GetSearchSuggestions", func(t *testing.T) {
				resp, err := new(SearchService).GetSearchSuggestions(ctx, &dto.GetSearchSuggestionsReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("GetSearchHistory", func(t *testing.T) {
				resp, err := new(SearchHistoryService).GetSearchHistory(ctx)
				checkLogin(t, resp == nil, err)
			})
			t.Run("GetUserProfile", func(t *testing.T) { resp, err := new(UserService).GetUserProfile(ctx); checkLogin(t, resp == nil, err) })
			t.Run("GetUsernameByUserID", func(t *testing.T) {
				resp, err := new(UserService).GetUsernameByUserID(ctx, "user", "proposal")
				checkLogin(t, resp == nil, err)
			})
			t.Run("UpdateUserProfile", func(t *testing.T) {
				resp, err := new(UserService).UpdateUserProfile(ctx, &dto.UpdateUserProfileReq{})
				checkLogin(t, resp == nil, err)
			})
			t.Run("ClearUsernameCooldown", func(t *testing.T) {
				resp, err := new(UserService).ClearUsernameCooldown(ctx, "user")
				checkLogin(t, resp == nil, err)
			})
			t.Run("LogSearch", func(t *testing.T) { checkLogin(t, true, new(SearchHistoryService).LogSearch(ctx, "math")) })
		})
	}
}
