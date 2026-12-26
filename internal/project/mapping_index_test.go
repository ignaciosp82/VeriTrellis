package project

import (
	"fmt"
	"slices"
	"testing"
)

func checkMappingIndex(t *testing.T) {
	first := indexMappings("first.yaml", mappingDocument{Requirements: []mappedRequirement{
		{ID: "A", Files: []string{"a.go"}, Tests: []string{"one", "one"}, Tasks: []string{"T"}},
		{ID: "B", Tests: []string{"other"}},
		{ID: "A", Tests: []string{"two"}},
	}})
	second := indexMappings("second.yaml", mappingDocument{Requirements: []mappedRequirement{
		{ID: "A", Files: []string{"a.go", "b.go"}, Tests: []string{"one"}, Tasks: []string{"T"}},
	}})
	set := mappingSet{documents: []configuredMappings{first, second}, tasks: map[string]TaskLink{"T": {ID: "T", DeclaredIn: "first.yaml"}}}
	item := RequirementDetails{ID: "A"}
	if err := attachTestLinks(set, &item); err != nil {
		t.Fatal(err)
	}
	want := []TestLink{{"one", "first.yaml"}, {"two", "first.yaml"}, {"one", "second.yaml"}}
	if !slices.Equal(item.Files, []string{"a.go", "b.go"}) || !slices.Equal(item.Tests, want) {
		t.Fatalf("files %v, tests %v", item.Files, item.Tests)
	}
	if len(item.Tasks) != 1 || item.Tasks[0].DeclaredIn != "first.yaml" ||
		!slices.Equal(item.Tasks[0].LinkedFrom, []string{"first.yaml", "second.yaml"}) {
		t.Fatalf("links: %+v", item)
	}
	bad := indexMappings("bad.yaml", mappingDocument{Requirements: []mappedRequirement{
		{ID: "A", Tests: []string{""}}, {ID: "  "}, {ID: "B", Tests: []string{""}},
	}})
	for id, reason := range map[string]string{"A": "test selector is empty", "B": "requirement ID is required", "C": "requirement ID is required"} {
		err := attachTestLinks(mappingSet{documents: []configuredMappings{bad}}, &RequirementDetails{ID: id})
		if err == nil || err.Error() != "mapping \"bad.yaml\": "+reason {
			t.Errorf("%s: %v", id, err)
		}
	}
}

func BenchmarkMappingLinks(b *testing.B) {
	for _, size := range []int{100, 1000, 5000} {
		doc := mappingDocument{}
		for i := range size {
			doc.Requirements = append(doc.Requirements, mappedRequirement{ID: fmt.Sprintf("REQ-%d", i)})
		}
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			for b.Loop() {
				set := mappingSet{documents: []configuredMappings{indexMappings("links.yaml", doc)}}
				for _, entry := range doc.Requirements {
					if err := attachTestLinks(set, &RequirementDetails{ID: entry.ID}); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}
