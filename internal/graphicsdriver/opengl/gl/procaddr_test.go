// Copyright 2026 The ggfx Authors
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

//go:build darwin || freebsd || linux || netbsd || windows

package gl

import "testing"

func TestDefaultContextCustomProcAddress(t *testing.T) {
	ctx := &defaultContext{}
	var queried []string
	ctx.SetProcAddressFunc(func(name string) uintptr {
		queried = append(queried, name)
		if name == "glFlush" {
			return 0xdeadbeef
		}
		return 0
	})

	g := procAddressGetter{ctx: ctx}
	if got := g.get("glFlush"); got != 0xdeadbeef {
		t.Fatalf("get(glFlush) = %#x, want 0xdeadbeef", got)
	}
	if err := g.error(); err != nil {
		t.Fatalf("unexpected error after custom hit: %v", err)
	}
	if len(queried) != 1 || queried[0] != "glFlush" {
		t.Fatalf("queried = %v, want [glFlush]", queried)
	}
}
