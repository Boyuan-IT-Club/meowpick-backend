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

package repo

import (
	"testing"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/model"
)

// Uninitialized repositories must not issue a database query for an empty selection.
func TestEmptyReferenceQueries(t *testing.T) {
	ctx := t.Context()
	courses := new(CourseRepo)
	if rows, n, err := courses.FindManyByTeacherIDs(ctx, nil, nil); err != nil || rows == nil || len(rows) != 0 || n != 0 {
		t.Errorf("courses=%v total=%d err=%v", rows, n, err)
	}
	for _, tc := range []struct {
		ids   []string
		limit int64
	}{{nil, 2}, {[]string{"t"}, 0}, {[]string{"t"}, -1}} {
		if rows, err := courses.FindRecentByTeacherIDs(ctx, tc.ids, tc.limit); err != nil || rows == nil || len(rows) != 0 {
			t.Errorf("recent=%v err=%v", rows, err)
		}
	}
	teachers := new(TeacherRepo)
	if rows, n, err := teachers.GetSuggestionsByNameAndIDs(ctx, "李", nil, nil); err != nil || rows == nil || len(rows) != 0 || n != 0 {
		t.Errorf("teachers=%v total=%d err=%v", rows, n, err)
	}
	if rows, err := teachers.FindSuggestionCandidates(ctx, "李", []string{}); err != nil || rows == nil || len(rows) != 0 {
		t.Errorf("candidates=%v err=%v", rows, err)
	}
	if rows, err := new(UserRepo).FindByIDs(ctx, nil); err != nil || rows == nil || len(rows) != 0 {
		t.Errorf("users=%v err=%v", rows, err)
	}
	if rows, err := new(MappingRepo).FindByCodes(ctx, model.MappingTypeCampus, nil); err != nil || len(rows) != 0 {
		t.Errorf("mapping=%v err=%v", rows, err)
	}
}

func TestBlankMappingRejectedBeforeLookup(t *testing.T) {
	if m, created, err := new(MappingRepo).CreateOrGet(t.Context(), model.MappingTypeDepartment, " \t "); err == nil || created || m != nil {
		t.Fatalf("mapping=%v created=%v err=%v", m, created, err)
	}
}

func TestUsernameComparisonIgnoresCase(t *testing.T) {
	if col := usernameCollation(); col.Locale != "en" || col.Strength != 2 {
		t.Fatalf("collation=%+v", col)
	}
}

func TestDeleteLikesWithoutTargetsIsNoOp(t *testing.T) {
	if err := new(LikeRepo).DeleteByTargets(t.Context(), nil, 1); err != nil {
		t.Fatal(err)
	}
}
