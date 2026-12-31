package echosec

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestGetEchoSecContext(t *testing.T) {
	want := EchoSecContext{Config: OApiEchoSec{Function: "do_stuff"}, Labels: []string{"foo1", "foo2"}}
	ctx := echo.New().NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())
	setDoubleContext(ctx, EchosecContextAttr, want)

	t.Run("from echo context", func(t *testing.T) {
		got, err := GetEchoSecContext(ctx)
		assert.NoError(t, err)
		assert.Equal(t, &want, got)
	})

	t.Run("from go context", func(t *testing.T) {
		got, err := GetEchoSecContext(ctx.Request().Context())
		assert.NoError(t, err)
		assert.Equal(t, &want, got)
	})
}

func TestGetEchoSecContextMissing(t *testing.T) {
	emptyEcho := echo.New().NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())
	for name, ctx := range map[string]any{
		"echo context":     emptyEcho,
		"go context":       context.Background(),
		"unsupported type": "not a context",
		"nil":              nil,
	} {
		t.Run(name, func(t *testing.T) {
			got, err := GetEchoSecContext(ctx)
			assert.Error(t, err)
			assert.Nil(t, got)
			assert.Nil(t, MustGetEchoSecContext(ctx))
		})
	}
}

func TestMustHaveLabels(t *testing.T) {
	ctx := context.WithValue(context.Background(), EchosecContextAttr, EchoSecContext{Labels: []string{"foo1", "foo2"}})

	assert.True(t, MustHaveLabels(ctx, "foo1"))
	assert.True(t, MustHaveLabels(ctx, "foo1", "foo2"))
	assert.False(t, MustHaveLabels(ctx, "foo3"))
	assert.False(t, MustHaveLabels(ctx, "foo1", "foo3"), "all the labels are required")
	assert.False(t, MustHaveLabels(context.Background(), "foo1"), "no EchoSec context")
}
