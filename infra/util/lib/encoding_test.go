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

package lib

import (
	"bytes"
	"context"
	"regexp"
	"testing"
)

func TestGzipRoundTrip(t *testing.T) {
	for _, raw := range [][]byte{nil, []byte("选课猫"), bytes.Repeat([]byte{0, 255}, 8192)} {
		data, err := GzipCompress(raw)
		if err != nil {
			t.Fatal(err)
		}
		got, err := GzipDecompress(data)
		if err != nil || !bytes.Equal(got, raw) {
			t.Fatalf("round trip size=%d err=%v", len(raw), err)
		}
		if _, err := GzipDecompress(data[:len(data)-1]); err == nil {
			t.Fatal("accepted truncated gzip")
		}
	}
	if _, err := GzipDecompress([]byte("not gzip")); err == nil {
		t.Fatal("accepted plain text")
	}
	if got, err := GzipDecompress(nil); got != nil || err != nil {
		t.Fatalf("empty=%v err=%v", got, err)
	}
}

func TestByteEncoding(t *testing.T) {
	b := IntToBytes(0x01020304)
	if !bytes.Equal(b, []byte{1, 2, 3, 4}) {
		t.Fatalf("byte order %x", b)
	}
	if n, err := BytesToInt(BuildBytes(b[:2], nil, b[2:])); err != nil || n != 0x01020304 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	for _, size := range []int{0, 3, 5} {
		if _, err := BytesToInt(make([]byte, size)); err == nil {
			t.Errorf("accepted %d bytes", size)
		}
	}
}

func TestContextFallback(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if NNCtx(nil) == nil || NNCtx(ctx).Err() != context.Canceled {
		t.Fatal("missing default or lost cancellation")
	}
}

func TestUIDFormat(t *testing.T) {
	if id := NewUID(); !regexp.MustCompile("^[0-9]{6}-[0-9]{6}-[a-f0-9]{4}$").MatchString(id) {
		t.Errorf("invalid id %q", id)
	}
}

func TestJSONFormatting(t *testing.T) {
	if got := JSONF([]string{"a", "b"}); got != `["a","b"]` {
		t.Errorf("JSON=%s", got)
	}
	if got := JSONF(make(chan int)); got != "" {
		t.Errorf("unsupported value encoded as %q", got)
	}
}
