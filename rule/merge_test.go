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
	"github.com/bazelbuild/buildtools/build"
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
	type testCase struct {
		// setup is an optional prep function
		setup func(t *testing.T, tc *testCase)
		// srcRule and dstRule are the rules being submitted to MergeRules.
		srcRule, dstRule *rule.Rule
		// if srcRule or dstRule are nil, src (string) and dst (string) will be
		// used to parse/load the rule.
		src, dst string
		// mergeable is the map submitted to MergeRules, if nil, "deps": true is
		// used as a default.
		mergeable map[string]bool
		// want is the desired formatted output
		want string
	}
	for name, tc := range map[string]*testCase{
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
		"strips src.deps ?after comment": {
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
		"merges src.deps list item before comments": {
			src: `
r(deps = [
    # before-a
    "a",
    # before-b
    "b",
])`,
			dst: `
r(deps = [
    # before-a
    "a",
])`,
			want: `
r(deps = [
    # before-a
    "a",
    # before-b
    "b",
])
`,
		},
		"prefer dst.deps list item before comment from dst": {
			src: `
r(deps = [
    # before-a-src
    "a",
    # before-b
    "b",
])`,
			dst: `
r(deps = [
    # before-a-dst
    "a",
])`,
			want: `
r(deps = [
    # before-a-dst
    "a",
    # before-b
    "b",
])
`,
		},
		"prefer dst.deps list item before comment from dst (non-parsed)": {
			setup: func(t *testing.T, tc *testCase) {
				tc.srcRule = rule.NewRule("r", "test")
				tc.dstRule = rule.NewRule("r", "test")

				srcA := &build.StringExpr{Value: "a"}
				srcB := &build.StringExpr{Value: "b"}
				dstA := &build.StringExpr{Value: "a"}
				dstB := &build.StringExpr{Value: "b"}

				// both src and dst have list item "a", dst is preferred, so
				// this comment is discarded.
				srcA.Comment().Before = []build.Comment{
					{Token: "# before-a-src"},
				}

				tc.srcRule.SetAttr("deps", &build.ListExpr{
					List: []build.Expr{srcA, srcB},
				})
				tc.dstRule.SetAttr("deps", &build.ListExpr{
					List: []build.Expr{dstA, dstB},
				})
			},
			want: `
r(
    name = "test",
    deps = [
        "a",
        "b",
    ],
)
`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			if tc.setup != nil {
				tc.setup(t, tc)
			}
			if tc.srcRule == nil {
				tc.srcRule = mustLoadRule(t, tc.src)
			}
			if tc.dstRule == nil {
				tc.dstRule = mustLoadRule(t, tc.dst)
			}
			if tc.mergeable == nil {
				tc.mergeable = map[string]bool{"deps": true}
			}
			rule.MergeRules(tc.srcRule, tc.dstRule, tc.mergeable, "<in-memory>")
			want := strings.TrimSpace(tc.want)
			got := ruleString(tc.dstRule)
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
