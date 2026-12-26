package project

import "testing"

func TestMappedFilePaths(t *testing.T) {
	t.Run("indexed documents", checkMappingIndex)
	for file, valid := range map[string]bool{
		"src/cart.go": true, "app/[id]/page.tsx": true, "app/[[...slug]]/page.tsx": true,
		"src/*.go": false, "src/cart?.go": false, "../cart.go": false, ".": false,
	} {
		var files []string
		if err := appendMappedFiles(&files, "map.yaml", []string{file}); (err == nil) != valid {
			t.Errorf("%s: accepted %t, want %t (%v)", file, err == nil, valid, err)
		}
	}
}
