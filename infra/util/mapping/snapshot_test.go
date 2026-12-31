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

package mapping

import (
	"slices"
	"testing"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/model"
)

func TestLocalMappingSnapshot(t *testing.T) {
	d := newStaticData()
	ctx := t.Context()
	for _, kind := range []model.MappingType{model.MappingTypeCampus, model.MappingTypeDepartment, model.MappingTypeCategory} {
		d.updateSnapshot(&model.Mapping{Type: kind, Name: "测试", Code: 101, Canonical: true})
		d.updateSnapshot(&model.Mapping{Type: kind, Name: "测试", Code: 102})
		if id, ok := d.snapshotCode(kind, "测试"); !ok || id != 101 {
			t.Errorf("type=%d canonical id=%d found=%v", kind, id, ok)
		}
		got := d.GetNamesByCodes(ctx, kind, []int32{102, 999, 101, 102}, "未知")
		if !slices.Equal(got, []string{"测试", "未知", "测试", "测试"}) {
			t.Errorf("names=%q", got)
		}
	}
	if id, err := d.ResolveCampus(ctx, " 测试 "); err != nil || id != 101 {
		t.Errorf("campus=%d err=%v", id, err)
	}
	if _, err := d.ResolveCampus(ctx, "不存在"); err == nil {
		t.Fatal("resolved unknown campus")
	}
	delete(d.AllCampuses(), 101)
	if d.GetCampusIDByName("测试") != 101 || d.GetCampusNameByID(101) != "测试" {
		t.Fatal("caller mutated snapshot")
	}
	if d.GetBestDepartmentIDByKeyword("不存在") != 0 {
		t.Fatal("unexpected department")
	}
}

func TestMappingRequiresDependencies(t *testing.T) {
	d := newStaticData()
	ctx := t.Context()
	if d.InitWithDependencies(ctx, nil) == nil || d.Refresh(ctx) == nil {
		t.Fatal("initialized missing dependencies")
	}
	if _, err := d.ResolveOrCreateCategory(ctx, "类别"); err == nil {
		t.Fatal("created category without storage")
	}
	if _, err := d.ResolveOrCreateDepartment(ctx, "院系"); err == nil {
		t.Fatal("created department without storage")
	}
}
