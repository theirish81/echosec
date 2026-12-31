package echosec

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"regexp"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

// OApiConfig is configuration for EchoSec
type OApiConfig struct {
	basePath                 *string
	openapi                  []byte
	router                   routers.Router
	doc                      *openapi3.T
	validators               map[string]OApiValidationFunc
	openApiValidationEnabled bool
	vars                     []string
	skippers                 []*regexp.Regexp
}

// NewOApiConfig is a constructor for an EchoSec config.
// openapiB64 can be an OpenAPI definition, either plain text of compressed
func NewOApiConfig(openapi []byte, validators map[string]OApiValidationFunc, oapiValidationEnabled bool, skippers ...*regexp.Regexp) (OApiConfig, error) {
	cfg := OApiConfig{validators: validators, openApiValidationEnabled: oapiValidationEnabled}
	if skippers == nil {
		skippers = make([]*regexp.Regexp, 0)
	}
	cfg.skippers = skippers
	loader := openapi3.Loader{Context: context.Background()}
	oApiBytes := make([]byte, 0)

	bytesReader := bufio.NewReader(bytes.NewBuffer(openapi))
	testBytes, err := bytesReader.Peek(2) //read 2 bytes
	if isGzipped(testBytes) {
		r, err := gzip.NewReader(bytesReader)
		if err != nil {
			return cfg, err
		}
		oApiBytes, err = io.ReadAll(r)
		if err != nil {
			return cfg, err
		}
	} else {
		oApiBytes = openapi
	}
	if err != nil {
		return cfg, err
	}
	doc, err := loader.LoadFromData(oApiBytes)
	if err != nil {
		return cfg, err
	}
	cfg.doc = doc
	cfg.router, err = gorillamux.NewRouter(cfg.doc)
	return cfg, err
}

// WithVars sets a list of variables that can be found in the EchoSec context and may be handy during label condition
// evaluation
func (c *OApiConfig) WithVars(vars ...string) {
	c.vars = vars
}

// OApiEchoSec is the route EchoSec configuration
type OApiEchoSec struct {
	Function string   `yaml:"function"`
	Params   []string `yaml:"params"`
	Labels   []Label  `yaml:"labels"`
}

// EchoSecContext is the object containing key echosec information, such as the configuration that has been
// picked up, and the dynamic labels
type EchoSecContext struct {
	Config OApiEchoSec
	Labels []string
}

// Label is the configuration of one dynamic label, containing the label itself and the expr condition that
// activates the label
type Label struct {
	Condition string `yaml:"expression"`
	Label     string `yaml:"label"`
}

func isGzipped(b []byte) bool {
	if len(b) < 2 {
		return false
	}
	return b[0] == 0x1f && b[1] == 0x8b
}
