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

package cache

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/model"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

func TestMappingLookup(t *testing.T) {
	ctx := t.Context()
	kind := model.MappingTypeCampus
	var value string
	c := MappingCache{cache: offlineRedis(t, func(cmd redis.Cmder) error {
		if cmd.Name() != "hget" {
			t.Fatalf("unexpected %v", cmd.Args())
		}
		switch fmt.Sprint(cmd.Args()[1:]) {
		case "[mapping:{reference-mappings}:3:name_to_code 闵行校区]", "[mapping:{reference-mappings}:3:code_to_name 4]":
			cmd.(*redis.StringCmd).SetVal(value)
		default:
			t.Fatalf("lookup %v", cmd.Args())
		}
		return nil
	})}
	for _, tc := range []struct {
		raw      string
		want     int32
		hit, bad bool
	}{{"", 0, false, false}, {"4", 4, true, false}, {"2147483648", 0, false, true}, {"x", 0, false, true}} {
		value = tc.raw
		id, ok, err := c.GetCodeByKey(ctx, kind, "闵行校区")
		if id != tc.want || ok != tc.hit || (err != nil) != tc.bad {
			t.Errorf("raw=%q id=%d hit=%v err=%v", value, id, ok, err)
		}
	}
	value = "闵行校区"
	if name, ok, err := c.GetNameByCode(ctx, kind, 4); name != value || !ok || err != nil {
		t.Errorf("name=%q hit=%v err=%v", name, ok, err)
	}
	if names, err := c.GetNamesByCodes(ctx, kind, nil); len(names) != 0 || err != nil {
		t.Fatalf("empty names=%v err=%v", names, err)
	}
}

func TestSetMappingCanonicalFlag(t *testing.T) {
	for _, tc := range []struct {
		canonical bool
		flag      string
	}{{true, "1"}, {false, "0"}} {
		called := false
		c := MappingCache{cache: offlineRedis(t, func(cmd redis.Cmder) error {
			called = true
			if cmd.Name() != "eval" || fmt.Sprint(cmd.Args()[3:]) != "[mapping:{reference-mappings}:3:name_to_code mapping:{reference-mappings}:3:code_to_name A 4 "+tc.flag+"]" {
				t.Fatalf("mapping args %v", cmd.Args())
			}
			return nil
		})}
		if err := c.SetMapping(t.Context(), &model.Mapping{Type: model.MappingTypeCampus, Code: 4, Name: "A", Canonical: tc.canonical}); err != nil || !called {
			t.Fatalf("called=%v err=%v", called, err)
		}
	}
}

func TestCacheReadFailureIsNotAHit(t *testing.T) {
	failure := errors.New("offline")
	r := offlineRedis(t, func(redis.Cmder) error { return failure })
	ctx := t.Context()
	if _, ok, err := (&CommentCache{cache: r}).GetCount(ctx); ok || !errors.Is(err, failure) {
		t.Errorf("comments hit=%v err=%v", ok, err)
	}
	if _, ok, err := (&LikeCache{cache: r}).GetStatusByUserIdAndTarget(ctx, "u", "t"); ok || !errors.Is(err, failure) {
		t.Errorf("likes hit=%v err=%v", ok, err)
	}
}
