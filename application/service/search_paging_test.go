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
)

func TestSuggestionPagination(t *testing.T) {
	for _, tc := range []struct {
		p    *dto.PageParam
		want int64
	}{
		{nil, 10}, {&dto.PageParam{Page: 3, PageSize: 4}, 12}, {&dto.PageParam{Page: 1 << 62, PageSize: 100}, maxSuggestionCandidatesPerType},
	} {
		if got := searchSuggestionCandidateLimit(tc.p); got != tc.want {
			t.Errorf("limit(%+v)=%d, want %d", tc.p, got, tc.want)
		}
	}
	groups := []*teacherSuggestionGroup{{Rank: 1}, {Rank: 2}, {Rank: 3}}
	if got := pageTeacherSuggestionGroups(groups, nil); !slices.Equal(got, groups) {
		t.Fatalf("default page=%v", got)
	}
	if got := pageTeacherSuggestionGroups(groups, &dto.PageParam{Page: 2, PageSize: 2}); !slices.Equal(got, groups[2:]) {
		t.Fatalf("last page=%v", got)
	}
	if got := pageTeacherSuggestionGroups(groups, &dto.PageParam{Page: 3, PageSize: 2}); got == nil || len(got) != 0 {
		t.Fatalf("past end=%v", got)
	}
}

func TestSuggestionDedupBeforePaging(t *testing.T) {
	best := &dto.SearchSuggestionsVO{Type: "course", SearchValue: "A", Name: "best"}
	other := &dto.SearchSuggestionsVO{Type: "teacher", SearchValue: "A"}
	last := &dto.SearchSuggestionsVO{Type: "course", SearchValue: "B"}
	rows := []*rankedSearchSuggestion{nil, {}, {VO: &dto.SearchSuggestionsVO{Type: "course", SearchValue: "A"}, Rank: 20}, {VO: other, TypePriority: 1}, {VO: last}, {VO: best}}
	for i, want := range [][]*dto.SearchSuggestionsVO{{best, last}, {other}, {}} {
		got := sortAndPageSearchSuggestions(rows, &dto.PageParam{Page: int64(i + 1), PageSize: 2})
		if got == nil || !slices.Equal(got, want) {
			t.Errorf("page %d=%v, want %v", i+1, got, want)
		}
	}
}

func TestEqualRankSuggestionTypeOrder(t *testing.T) {
	for want, kind := range []string{"course", "teacher", "category", "department", "unknown"} {
		if got := searchSuggestionTypePriority(kind); got != want {
			t.Errorf("%s priority=%d want %d", kind, got, want)
		}
	}
}
