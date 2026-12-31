package echosec

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/routers"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

const computeGroupsURL = "http://localhost:8080/api/v1/compute/groups"

// runMiddleware sends a POST through the middleware, and reports whether the next handler was reached
func runMiddleware(t *testing.T, spec string, validator OApiValidationFunc, url string, skippers ...*regexp.Regexp) (echo.Context, bool, error) {
	t.Helper()
	validators := map[string]OApiValidationFunc{"do_stuff": validator}
	cfg, err := NewOApiConfig([]byte(spec), validators, false, skippers...)
	if err != nil {
		t.Fatal(err)
	}
	called := false
	handler := WithOpenApiConfig(cfg)(func(c echo.Context) error {
		called = true
		return nil
	})
	ctx := echo.New().NewContext(httptest.NewRequest(http.MethodPost, url, nil), httptest.NewRecorder())
	err = handler(ctx)
	return ctx, called, err
}

func allow(echo.Context, []string) error { return nil }

func TestValidatorDenies(t *testing.T) {
	denied := errors.New("denied")
	_, called, err := runMiddleware(t, openapi, func(echo.Context, []string) error { return denied }, computeGroupsURL)
	assert.ErrorIs(t, err, denied)
	assert.False(t, called)
}

func TestValidatorNotFound(t *testing.T) {
	spec := strings.Replace(openapi, "function: do_stuff", "function: unknown", 1)
	_, called, err := runMiddleware(t, spec, allow, computeGroupsURL)
	assert.EqualError(t, err, "validator function not found")
	assert.False(t, called)
}

func TestMissingEchosecExtension(t *testing.T) {
	spec, _, _ := strings.Cut(openapi, "      x-echosec:")
	_, called, err := runMiddleware(t, spec, allow, computeGroupsURL)
	assert.EqualError(t, err, "validator function not found")
	assert.False(t, called)
}

func TestInvalidEchosecExtension(t *testing.T) {
	spec, _, _ := strings.Cut(openapi, "      x-echosec:")
	_, called, err := runMiddleware(t, spec+"      x-echosec: nope", allow, computeGroupsURL)
	assert.EqualError(t, err, "error in local configuration")
	assert.False(t, called)
}

func TestRouteNotFound(t *testing.T) {
	_, called, err := runMiddleware(t, openapi, allow, "http://localhost:8080/api/v1/nope")
	assert.ErrorIs(t, err, routers.ErrPathNotFound)
	assert.False(t, called)
}

func TestSkippers(t *testing.T) {
	deny := func(echo.Context, []string) error { return errors.New("denied") }

	t.Run("matching path bypasses the validator", func(t *testing.T) {
		_, called, err := runMiddleware(t, openapi, deny, computeGroupsURL, regexp.MustCompile("^/health$"), regexp.MustCompile("^/api/v1/compute/"))
		assert.NoError(t, err)
		assert.True(t, called)
	})

	t.Run("non matching path is still validated", func(t *testing.T) {
		_, called, err := runMiddleware(t, openapi, deny, computeGroupsURL, regexp.MustCompile("^/health$"))
		assert.Error(t, err)
		assert.False(t, called)
	})
}

func TestLabelsNotMatching(t *testing.T) {
	ctx, called, err := runMiddleware(t, openapi, allow, computeGroupsURL)
	assert.NoError(t, err)
	assert.True(t, called)
	ectx, err := GetEchoSecContext(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "do_stuff", ectx.Config.Function)
	assert.Equal(t, []string{"great"}, ectx.Config.Params)
	assert.Empty(t, ectx.Labels)
}

func TestEvaluator(t *testing.T) {
	ctx := echo.New().NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())
	evaluator := newEvaluator([]string{"foo"})
	labels := []Label{{Label: "isBar", Condition: `foo == "bar"`}}

	// the second and third evaluations reuse the compiled condition, against different values
	for _, tc := range []struct {
		foo  string
		want []string
	}{
		{"bar", []string{"isBar"}},
		{"other", []string{}},
		{"bar", []string{"isBar"}},
	} {
		ctx.Set("foo", tc.foo)
		got, err := evaluator.Eval(ctx, "op", labels)
		assert.NoError(t, err)
		assert.Equal(t, tc.want, got)
	}

	_, err := evaluator.Eval(ctx, "op", []Label{{Label: "broken", Condition: "foo =="}})
	assert.Error(t, err)

	got, err := evaluator.Eval(ctx, "op", []Label{{Label: "notBool", Condition: `"a string"`}})
	assert.NoError(t, err)
	assert.Empty(t, got, "non boolean results do not activate a label")
}
