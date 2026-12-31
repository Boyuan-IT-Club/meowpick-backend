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

	"github.com/Boyuan-IT-Club/Meowpick-Backend/application/dto"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/model"
)

func TestCoursePreviewOnlyMatchesExistingReferences(t *testing.T) {
	a := new(CourseAssembler)
	teachers := []*dto.TeacherVO{{ID: "known"}, {Name: "new"}}
	campuses := []string{"普陀校区", "unknown"}
	want := &model.Course{ID: "c", Name: "math", Code: "M", Campuses: []int32{3}, TeacherIDs: []string{"known"}}
	got, err := a.ToCourseDBDryRun(t.Context(), &dto.CourseVO{ID: "c", Name: "math", Code: "M", Campuses: campuses, Teachers: teachers})
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("preview=%+v err=%v", got, err)
	}
	got, err = a.ToCourseDBDryRunFromProposalCourse(t.Context(), &dto.ProposalCourseVO{ID: "c", Name: "math", Code: "M", Campuses: campuses, Teachers: teachers})
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("proposal preview=%+v err=%v", got, err)
	}
}

func TestPastEndCoursePagePreservesTotal(t *testing.T) {
	p := &dto.PageParam{Page: 3, PageSize: 10}
	got, err := new(CourseAssembler).ToPaginatedCourses(t.Context(), nil, 15, p)
	if err != nil || got == nil || got.Total != 15 || len(got.Courses) != 0 || !reflect.DeepEqual(got.PageParam, p) {
		t.Fatalf("page=%+v err=%v", got, err)
	}
}

func TestPrefetchedCourseMappings(t *testing.T) {
	course := &model.Course{ID: "c", Code: "M", Name: "math", Campuses: []int32{4, 3}, Category: 999, Department: 888}
	ctx := withPrefetchedCourseMappingNames(t.Context(), []*model.Course{nil, course, course})
	got, err := new(CourseAssembler).ToProposalCourseVOFromCourse(ctx, course)
	if err != nil || got == nil || got.ID != "c" || got.Category != "未知分类" || got.Department != "未知开课院系" || !reflect.DeepEqual(got.Campuses, []string{"闵行校区", "普陀校区"}) || got.Teachers == nil || len(got.Teachers) != 0 {
		t.Fatalf("course=%+v err=%v", got, err)
	}
	if name := mappingNameFromContext(ctx, model.MappingTypeCampus, 2); name != "临港校区" {
		t.Errorf("uncached campus=%q", name)
	}
}
