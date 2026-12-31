package echosec

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewOApiConfigInvalidInput(t *testing.T) {
	gzipped, err := base64.StdEncoding.DecodeString(openapiGzipped)
	assert.NoError(t, err)

	for name, input := range map[string][]byte{
		"nil":                nil,
		"single byte":        []byte("a"),
		"malformed yaml":     []byte("openapi: [3.0.1"),
		"broken gzip header": {0x1f, 0x8b, 0x00},
		"truncated gzip":     gzipped[:len(gzipped)/2],
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewOApiConfig(input, nil, false)
			assert.Error(t, err)
		})
	}
}

func TestIsGzipped(t *testing.T) {
	assert.True(t, isGzipped([]byte{0x1f, 0x8b}))
	assert.False(t, isGzipped([]byte("openapi")))
	assert.False(t, isGzipped([]byte{0x1f}))
	assert.False(t, isGzipped(nil))
}
