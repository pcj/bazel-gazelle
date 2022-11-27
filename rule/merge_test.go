/* Copyright 2021 The Bazel Authors. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

   http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package rule_test

import (
	"strings"
	"testing"

	"github.com/bazelbuild/bazel-gazelle/rule"
	"github.com/google/go-cmp/cmp"
)

func TestMergeRulesPrivateAttributes(t *testing.T) {
	t.Run("private attributes are merged", func(t *testing.T) {
		src := rule.NewRule("go_library", "go_default_library")
		privateAttrKey := "_my_private_attr"
		privateAttrVal := "private_value"
		src.SetPrivateAttr(privateAttrKey, privateAttrVal)
		dst := rule.NewRule("go_library", "go_default_library")
		rule.MergeRules(src, dst, map[string]bool{}, "")
		if dst.PrivateAttr(privateAttrKey).(string) != privateAttrVal {
			t.Fatalf("private attributes are merged: got %v; want %s",
				dst.PrivateAttr(privateAttrKey), privateAttrVal)
		}
	})
}

func TestMergeRules(t *testing.T) {
	for name, tc := range map[string]struct {
		src, dst  string
		mergeable map[string]bool
		want      string
	}{
		"degenerate": {
			src:  `r()`,
			dst:  `r()`,
			want: `r()`,
		},
		"overrides dst.deps when src.deps present": {
			src:  `r(deps = ["src"])`,
			dst:  `r(deps = ["dst"])`,
			want: `r(deps = ["src"])`,
		},
		"adds src.deps when dst.deps not present": {
			src:  `r(deps = ["src"])`,
			dst:  `r()`,
			want: `r(deps = ["src"])`,
		},
		"removes dst.deps when src.deps not present": {
			src:  `r()`,
			dst:  `r(deps = ["dst"])`,
			want: `r()`,
		},
		"preserves src.deps list item suffix comment": {
			src: `
r(deps = [
    "src",  # suffix
])`,
			dst: `r()`,
			want: `
r(deps = [
    "src",  # suffix
])
`,
		},
		"preserves src.deps list item before comment": {
			src: `
r(deps = [
    # before
    "src",
])`,
			dst: `r()`,
			want: `
r(deps = [
    # before
    "src",
])
`,
		},
		"preserves src.deps before comment": {
			src: `
r(
    name = "foo",
    deps =
        # before
        ["src"],
)`,
			dst: `r()`,
			want: `
r(
    name = "foo",
    deps =
    # before
    ["src"],
)`,
		},
		"strips src.deps after comment": {
			src: `
r(
    name = "foo",
    deps = 
        ["src"],
        # after
        ,
)`,
			dst: `r()`,
			want: `
r(
    name = "foo",
    deps = ["src"],
)`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			if tc.mergeable == nil {
				tc.mergeable = map[string]bool{"deps": true}
			}
			src := mustLoadRule(t, tc.src)
			dst := mustLoadRule(t, tc.dst)
			rule.MergeRules(src, dst, tc.mergeable, "<in-memory>")
			want := strings.TrimSpace(tc.want)
			got := ruleString(dst)
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("MergeRules() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func mustLoadRule(t *testing.T, content string) *rule.Rule {
	f, err := rule.LoadData("<in-memory>", "", []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Rules) != 1 {
		t.Fatal("want 1 rule, got:", len(f.Rules))
	}
	return f.Rules[0]
}

func ruleString(r *rule.Rule) string {
	file := rule.EmptyFile("", "")
	r.Insert(file)
	return strings.TrimSpace(string(file.Format()))
}
