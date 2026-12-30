//go:build !goexperiment.jsonv2

package project

import "encoding/json"

// Keep the same canonical bytes when built with GOEXPERIMENT=nojsonv2.
func encodeGroupTemplate(t groupTemplate) ([]byte, error) {
	return json.Marshal(t)
}
