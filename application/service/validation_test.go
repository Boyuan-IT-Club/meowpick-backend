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

	"github.com/Boyuan-IT-Club/Meowpick-Backend/application/assembler"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/application/dto"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/model"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/types/consts"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/types/errno"
	"github.com/Boyuan-IT-Club/go-kit/errorx"
)

func TestRejectedWritesAfterLogin(t *testing.T) {
	ctx := context.WithValue(t.Context(), consts.CtxUserID, "user")
	check := func(err error, want int32) {
		t.Helper()
		var se errorx.StatusError
		if !errors.As(err, &se) || se.Code() != want {
			t.Errorf("error=%v want code %d", err, want)
		}
	}
	likes := new(LikeService)
	_, err := likes.ToggleLike(ctx, nil)
	check(err, errno.ErrLikeTargetNotFound)
	_, err = likes.ToggleLike(ctx, &dto.ToggleLikeReq{TargetID: "id", TargetType: "other"})
	check(err, errno.ErrLikeTargetTypeInvalid)
	_, err = new(CommentService).CreateComment(ctx, &dto.CreateCommentReq{Content: " "})
	check(err, errno.ErrCommentInvalidContent)
	s := new(ProposalService)
	_, err = s.CreateProposal(ctx, &dto.CreateProposalReq{Title: "  "})
	check(err, errno.ErrProposalInvalidField)
	_, err = s.ResubmitProposal(ctx, &dto.ResubmitProposalReq{ProposalID: "id", Title: "missing course"})
	check(err, errno.ErrProposalInvalidField)
}

func TestProposalFieldSuggestions(t *testing.T) {
	ctx := context.WithValue(t.Context(), consts.CtxUserID, "user")
	s := new(ProposalService)
	resp, err := s.GetProposalFieldSuggestions(ctx, &dto.GetProposalFieldSuggestionsReq{Field: consts.FieldCampus, Keyword: "闵行"})
	if err != nil || resp == nil || resp.Code != 0 || resp.Field != consts.FieldCampus || resp.Total != 1 || len(resp.Suggestions) != 1 {
		t.Fatalf("campus=%+v err=%v", resp, err)
	}
	if row := resp.Suggestions[0]; row.ID != "4" || row.Label != "闵行校区" || row.Value != row.Label {
		t.Errorf("campus=%+v", row)
	}
	for _, field := range []string{consts.FieldDepartment, consts.FieldCategory, consts.FieldCampus} {
		got, err := s.GetProposalFieldSuggestions(ctx, &dto.GetProposalFieldSuggestionsReq{Field: field, Keyword: "nonexistent-fixture"})
		if err != nil || got == nil || got.Total != 0 || got.Suggestions == nil || len(got.Suggestions) != 0 {
			t.Errorf("field=%s got=%+v err=%v", field, got, err)
		}
	}
	_, err = s.GetProposalFieldSuggestions(ctx, &dto.GetProposalFieldSuggestionsReq{Field: "other"})
	var se errorx.StatusError
	if !errors.As(err, &se) || se.Code() != errno.ErrProposalInvalidField {
		t.Fatalf("unsupported field err=%v", err)
	}
}

func TestApprovalCourseFallback(t *testing.T) {
	s := ProposalService{CourseAssembler: new(assembler.CourseAssembler)}
	p := &model.Proposal{Course: &model.ProposalCourse{Name: "original"}}
	req := &dto.ToggleProposalReq{FinalCourse: &dto.ProposalCourseVO{Name: "revision"}}
	got, err := s.resolveFinalCourse(t.Context(), req, p)
	if err != nil || got == nil || got.Name != "revision" || p.Course.Name != "original" {
		t.Fatalf("override=%v err=%v", got, err)
	}
	req.FinalCourse = nil
	got, err = s.resolveFinalCourse(t.Context(), req, p)
	if err != nil || got == nil || got.Name != "original" {
		t.Fatalf("fallback=%v err=%v", got, err)
	}
	p.Course = nil
	if got, err = s.resolveFinalCourse(t.Context(), req, p); err != nil || got != nil {
		t.Fatalf("empty=%v err=%v", got, err)
	}
}

func TestUnapprovedProposalsSkipFinalCourseLookup(t *testing.T) {
	rows := []*dto.ProposalVO{{Status: consts.ProposalStatusPending}, {Status: consts.ProposalStatusRejected}}
	new(ProposalService).attachFinalCourses(t.Context(), rows)
	for _, p := range rows {
		if p.FinalCourse != nil {
			t.Errorf("%s unexpectedly has final course", p.Status)
		}
	}
}

func TestZeroContributionDoesNotWrite(t *testing.T) {
	s := ProposalService{CourseAssembler: new(assembler.CourseAssembler)}
	if err := s.settleContributionStrict(t.Context(), &model.Proposal{}, nil); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	got := s.courseToProposalCourseVO(ctx, &model.Course{Name: "math", Code: "M", Campuses: []int32{3}})
	if got == nil || got.Code != "M" || got.Name != "math" || len(got.Campuses) != 1 || got.Campuses[0] != "普陀校区" {
		t.Fatalf("fallback course=%+v", got)
	}
}
