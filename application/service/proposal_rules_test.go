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
	"slices"
	"testing"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/application/dto"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/types/consts"
)

func TestDailyProposalLimit(t *testing.T) {
	for score, want := range map[int64]int64{0: 5, 99: 5, 100: 10, 499: 10, 500: 20, 501: 20} {
		if got := getDailyProposalLimit(score); got != want {
			t.Errorf("score %d: got %d, want %d", score, got, want)
		}
	}
}

func TestContributionScore(t *testing.T) {
	original := &dto.ProposalCourseVO{Name: "数学", Category: "专业", Department: "理学院", Campuses: []string{"A", "B"}, Teachers: []*dto.TeacherVO{{Name: "李"}, {Name: "王"}, nil}}
	final := &dto.ProposalCourseVO{Name: " 数学 ", Category: "专业", Department: "理学院", Campuses: []string{"B", "A", "A", " "}, Teachers: []*dto.TeacherVO{nil, {Name: " 王 "}, {Name: "李", Title: "教授"}}}
	check := func(want int64) {
		t.Helper()
		if got := calcContributionScore(original, final); got != want {
			t.Fatalf("score=%d, want %d", got, want)
		}
	}
	check(5)
	final.Teachers[1].Name = "张"
	check(4)
	final.Campuses = nil
	check(3)
	final.Department = "文学院"
	check(2)
	final.Category = "公共"
	check(1)
	final.Name = "物理"
	check(0)
	if calcContributionScore(original, nil) != 0 || calcContributionScore(nil, original) != 0 {
		t.Fatal("missing course earned points")
	}
}

func TestContributionOnlyVisibleToCreator(t *testing.T) {
	rows := []*dto.ProposalVO{{UserID: "owner", Contribution: 4}, nil, {UserID: "other", Contribution: 5}}
	filterContributionVisibility(rows, "owner")
	if rows[0].Contribution != 4 || rows[2].Contribution != -1 {
		t.Fatalf("contributions %d, %d", rows[0].Contribution, rows[2].Contribution)
	}
}

func TestProposalFilterMixedArrayFormats(t *testing.T) {
	got := normalizeJSONArrayParam([]string{"A", ` ["B","C"] `, "[bad", "[]"})
	if !slices.Equal(got, []string{"A", "B", "C", "[bad"}) {
		t.Fatalf("filters=%q", got)
	}
}

func TestChangeLogLabels(t *testing.T) {
	s := new(ChangeLogService)
	for _, tc := range []struct {
		action         int32
		name, timeline string
	}{
		{consts.ActionTypeCreateProposal, "create", "CREATE"},
		{consts.ActionTypeDeleteProposal, "delete", "DELETE"},
		{consts.ActionTypeUpdateProposal, "update", "UPDATE"},
		{consts.ActionTypeApproveProposal, "approve", "APPROVE"},
		{consts.ActionTypeRejectProposal, "reject", "REJECT"},
		{consts.ActionTypeGrantAdmin, "unknown", "GRANT_ADMIN"}, {consts.ActionTypeRevokeAdmin, "unknown", "REVOKE_ADMIN"}, {-1, "unknown", "UNKNOWN"},
	} {
		if got, line := s.getActionTypeName(tc.action), s.getTimelineActionType(tc.action); got != tc.name || line != tc.timeline {
			t.Errorf("action %d: %q/%q, want %q/%q", tc.action, got, line, tc.name, tc.timeline)
		}
	}
}
