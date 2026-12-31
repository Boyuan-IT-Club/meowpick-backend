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

package assembler

import (
	"reflect"
	"testing"
	"time"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/application/dto"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/model"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/types/consts"
)

func TestProposalStorage(t *testing.T) {
	ctx := t.Context()
	a := ProposalAssembler{CourseAssembler: new(CourseAssembler)}
	course := &dto.ProposalCourseVO{Code: "CS", Name: "编译", Department: "软件", Category: "专业", Campuses: []string{"闵行校区"}, Teachers: []*dto.TeacherVO{{ID: "t", Name: "李", Title: "教授", Department: "计算机"}}}
	rows, err := a.ToProposalDBArray(ctx, []*dto.ProposalVO{{ID: "p", UserID: "u", Status: consts.ProposalStatusPending, Contribution: -1, Course: course}, {Status: consts.ProposalStatusApproved, Contribution: 4}})
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows=%v err=%v", rows, err)
	}
	if rows[0].ID != "p" || rows[0].UserID != "u" || rows[0].Contribution != 0 || rows[0].Status != 1 || rows[1].Status != 2 || rows[1].Contribution != 4 || rows[1].Course != nil {
		t.Fatalf("stored %+v %+v", rows[0], rows[1])
	}
	got, err := a.CourseAssembler.ToProposalCourseVO(ctx, rows[0].Course)
	if err != nil || !reflect.DeepEqual(got, course) {
		t.Fatalf("round trip=%+v err=%v", got, err)
	}
}

func TestCommentStorage(t *testing.T) {
	a := new(CommentAssembler)
	now := time.Unix(100, 0)
	rows, err := a.ToCommentDBArray(t.Context(), []*dto.CommentVO{nil, {ID: "c", Content: "好", Tags: []string{"推荐"}, UserID: "u", CourseID: "course", CreatedAt: now, UpdatedAt: now}})
	want := []*model.Comment{{ID: "c", Content: "好", Tags: []string{"推荐"}, UserID: "u", CourseID: "course", CreatedAt: now, UpdatedAt: now}}
	if err != nil || !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	if empty, err := a.ToCommentDBArray(t.Context(), nil); err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("empty=%v err=%v", empty, err)
	}
}

func TestTeacherWithoutDepartment(t *testing.T) {
	a := new(TeacherAssembler)
	ctx := t.Context()
	rows := a.ToTeacherDBArray(ctx, []*dto.TeacherVO{{ID: "a", Name: "张", Title: "教授"}, {ID: "b", Name: "王"}})
	if len(rows) != 2 || rows[0].Department != 0 {
		t.Fatalf("storage=%v", rows)
	}
	got := a.ToTeacherVOArray(ctx, rows)
	if len(got) != 2 || got[0].ID != "a" || got[0].Title != "教授" || got[0].Department != "未知开课院系" || got[1].Name != "王" {
		t.Fatalf("teachers=%v", got)
	}
	if a.ToTeacherDBArray(ctx, nil) != nil || a.ToTeacherVOArray(ctx, nil) != nil {
		t.Fatal("expected nil for empty input")
	}
}

func TestChangeLogStorage(t *testing.T) {
	now := time.Unix(10, 0)
	got, err := new(ChangeLogAssembler).ToChangeLogDB(t.Context(), &dto.ChangeLogVO{ID: "l", TargetID: "t", TargetType: 2, Action: 5, Content: "reason", UpdateSource: 1, ProposalID: "p", UserID: "u", UpdatedAt: now})
	want := &model.ChangeLog{ID: "l", TargetID: "t", TargetType: 2, Action: 5, Content: "reason", UpdateSource: 1, ProposalID: "p", UserID: "u", UpdatedAt: now}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("log=%+v err=%v", got, err)
	}
}
