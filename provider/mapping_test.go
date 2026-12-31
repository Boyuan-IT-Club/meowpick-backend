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

package provider

import (
	"testing"

	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/cache"
	"github.com/Boyuan-IT-Club/Meowpick-Backend/infra/repo"
)

func TestInitMappingRequiresBothDependencies(t *testing.T) {
	if InitMapping(nil, new(cache.MappingCache)) == nil {
		t.Error("accepted missing repository")
	}
	if InitMapping(new(repo.MappingRepo), nil) == nil {
		t.Error("accepted missing cache")
	}
}
