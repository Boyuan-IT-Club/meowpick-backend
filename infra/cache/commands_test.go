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
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/model"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

// go-zero pools clients by address. Use a distinct address per test run and
// intercept commands before dialing, even when the suite runs with -count.
type commandHook struct{ process redis.ProcessHook }

func (h commandHook) ProcessHook(redis.ProcessHook) redis.ProcessHook { return h.process }
func (commandHook) DialHook(redis.DialHook) redis.DialHook {
	return func(context.Context, string, string) (net.Conn, error) { return nil, errors.New("unexpected dial") }
}
func (commandHook) ProcessPipelineHook(redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(context.Context, []redis.Cmder) error { return errors.New("unexpected pipeline") }
}

func offlineRedis(t *testing.T, fn func(redis.Cmder) error) *redis.Redis {
	t.Helper()
	hook := commandHook{func(_ context.Context, cmd redis.Cmder) error { return fn(cmd) }}
	r, err := redis.NewRedis(redis.RedisConf{Host: fmt.Sprintf("cache-%d.invalid:6379", time.Now().UnixNano()), Type: redis.NodeType, NonBlock: true}, redis.WithHook(hook))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCommentCountCache(t *testing.T) {
	ctx := t.Context()
	var value string
	var deleted int
	r := offlineRedis(t, func(cmd redis.Cmder) error {
		args := cmd.Args()
		if args[1] != CommentCountCacheKey {
			t.Fatalf("key=%v", args)
		}
		switch cmd.Name() {
		case "get":
			cmd.(*redis.StringCmd).SetVal(value)
		case "del":
			deleted++
		case "set":
			if fmt.Sprint(args[2:]) != "[42 ex 90]" {
				t.Fatalf("count/ttl=%v", args)
			}
		default:
			t.Fatalf("unexpected command %v", args)
		}
		return nil
	})
	c := CommentCache{cache: r}
	if err := c.SetCount(ctx, 42, 90*time.Second); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		raw      string
		want     int64
		hit, bad bool
	}{{"", 0, false, false}, {"0", 0, true, false}, {"42", 42, true, false}, {"bad", 0, false, true}} {
		value = tc.raw
		n, ok, err := c.GetCount(ctx)
		if n != tc.want || ok != tc.hit || (err != nil) != tc.bad {
			t.Errorf("input %q: count=%d hit=%v err=%v", value, n, ok, err)
		}
	}
	if deleted != 1 {
		t.Fatalf("expected one corrupt entry eviction, got %d", deleted)
	}
	if err := c.DeleteCount(ctx); err != nil || deleted != 2 {
		t.Fatalf("delete count=%d err=%v", deleted, err)
	}
}

func TestLikeCacheSeparatesFalseFromMiss(t *testing.T) {
	var raw string
	var deleted bool
	r := offlineRedis(t, func(cmd redis.Cmder) error {
		args := cmd.Args()
		if args[1] != LikeStatusCacheKey+"u:p" {
			t.Fatalf("key=%v", args)
		}
		switch cmd.Name() {
		case "get":
			cmd.(*redis.StringCmd).SetVal(raw)
		case "del":
			deleted = true
		case "set":
			if fmt.Sprint(args[2:]) != "[false ex 60]" {
				t.Fatalf("status/ttl=%v", args)
			}
		default:
			t.Fatalf("unexpected %v", args)
		}
		return nil
	})
	c := LikeCache{cache: r}
	if err := c.SetStatusByUserIdAndTarget(t.Context(), "u", "p", false, time.Minute); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		value           string
		liked, hit, bad bool
	}{{"", false, false, false}, {"false", false, true, false}, {"true", true, true, false}, {"invalid", false, false, true}} {
		raw = tc.value
		liked, hit, err := c.GetStatusByUserIdAndTarget(t.Context(), "u", "p")
		if liked != tc.liked || hit != tc.hit || (err != nil) != tc.bad || deleted != tc.bad {
			t.Errorf("%q: liked=%v hit=%v err=%v deleted=%v", raw, liked, hit, err, deleted)
		}
	}
}

func TestModerationWindow(t *testing.T) {
	var result any
	r := offlineRedis(t, func(cmd redis.Cmder) error {
		if cmd.Name() != "eval" || fmt.Sprint(cmd.Args()[3:]) != "[meowpick:moderation:comment:u 60]" {
			t.Fatalf("rate limit arguments %v", cmd.Args())
		}
		if result == nil {
			return errors.New("offline")
		}
		cmd.(interface{ SetVal(any) }).SetVal(result)
		return nil
	})
	l := ModerationRateLimiter{cache: r}
	for _, tc := range []struct {
		count      any
		allow, bad bool
	}{{int64(10), true, false}, {int64(11), false, false}, {"bad", false, true}, {nil, false, true}} {
		result = tc.count
		ok, err := l.AllowComment(t.Context(), "u")
		if ok != tc.allow || (err != nil) != tc.bad {
			t.Errorf("count=%v allowed=%v err=%v", result, ok, err)
		}
	}
}

func TestMappingWarmPublishesCanonicalCode(t *testing.T) {
	var writes []string
	var published bool
	r := offlineRedis(t, func(cmd redis.Cmder) error {
		args := cmd.Args()
		switch cmd.Name() {
		case "hset":
			if !strings.Contains(args[1].(string), "{reference-mappings}") || !strings.Contains(args[1].(string), ":tmp:") {
				t.Fatalf("not staging %v", args)
			}
			writes = append(writes, fmt.Sprint(args[2:]))
		case "eval":
			if len(args) != 15 || len(writes) != 4 {
				t.Fatalf("premature publish %v", args)
			}
			for i := 3; i < 9; i++ {
				if !strings.HasPrefix(args[i].(string), args[i+6].(string)+":tmp:") {
					t.Fatalf("mismatched keys %v", args)
				}
			}
			published = true
		default:
			t.Fatalf("unexpected %v", args)
		}
		return nil
	})
	c := MappingCache{cache: r}
	kind := model.MappingTypeCategory
	err := c.Warm(t.Context(), []*model.Mapping{{Type: kind, Code: 1, Name: "A"}, {Type: kind, Code: 4, Name: "A", Canonical: true}, {Type: kind, Code: 3, Name: "A", Canonical: true}})
	if err != nil || !published || !slices.Equal(writes, []string{"[1 A]", "[4 A]", "[3 A]", "[A 3]"}) {
		t.Fatalf("writes=%v published=%v err=%v", writes, published, err)
	}
}

func TestMappingWarmCleansUpFailedWrite(t *testing.T) {
	failure := errors.New("write failed")
	var cleaned bool
	c := MappingCache{cache: offlineRedis(t, func(cmd redis.Cmder) error {
		switch cmd.Name() {
		case "hset":
			return failure
		case "del":
			cleaned = len(cmd.Args()) == 7
			for _, key := range cmd.Args()[1:] {
				if !strings.Contains(key.(string), ":tmp:") {
					t.Fatalf("live key deleted %v", key)
				}
			}
		default:
			t.Fatalf("unexpected command %v", cmd.Args())
		}
		return nil
	})}
	if err := c.Warm(t.Context(), []*model.Mapping{{Type: model.MappingTypeCampus, Name: "A", Code: 9}}); !errors.Is(err, failure) || !cleaned {
		t.Fatalf("cleaned=%v err=%v", cleaned, err)
	}
}
