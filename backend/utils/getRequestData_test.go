package utils

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type optionalDTO struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type requiredDTO struct {
	Name string `json:"name" binding:"required"`
}

type reqWithURI struct {
	ID uint `uri:"id" binding:"required"`
}

// pointerDTO uses plain `required` on a pointer - the only conditional-ish
// semantics validator v9 supports (a present pointer must be non-nil)
type pointerDTO struct {
	Value *string `json:"value" binding:"required"`
}

func doBody(t *testing.T, body string, contentLength int64, setBodyReader bool) (*gin.Context, *http.Request) {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/x?id=1", nil)
	if setBodyReader {
		r.Body = io.NopCloser(bytes.NewReader([]byte(body)))
	}
	r.Header.Set("Content-Type", "application/json")
	r.ContentLength = contentLength
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = r
	c.Params = gin.Params{{Key: "id", Value: "1"}}
	return c, r
}

func TestOptionalNoBody(t *testing.T) {
	c, _ := doBody(t, "", 0, false)
	err, _, data := GetRequestData[reqWithURI, optionalDTO](c)
	if err != nil {
		t.Fatalf("expected no error, got %+v", err)
	}
	if *data != (optionalDTO{}) {
		t.Fatalf("expected zero value, got %+v", *data)
	}
}

func TestRequiredNoBody(t *testing.T) {
	c, _ := doBody(t, "", 0, false)
	err, _, _ := GetRequestData[reqWithURI, requiredDTO](c)
	if err == nil || err.Code != 422 {
		t.Fatalf("expected 422, got %+v", err)
	}
}

func TestWhitespaceBody(t *testing.T) {
	c, _ := doBody(t, "   \n ", 4, true)
	err, _, data := GetRequestData[reqWithURI, optionalDTO](c)
	if err != nil {
		t.Fatalf("expected no error, got %+v", err)
	}
	if *data != (optionalDTO{}) {
		t.Fatalf("expected zero value, got %+v", *data)
	}
}

func TestValidBodyPreserved(t *testing.T) {
	payload := `{"name":"x","count":2}`
	c, _ := doBody(t, payload, int64(len(payload)), true)
	err, _, data := GetRequestData[reqWithURI, optionalDTO](c)
	if err != nil {
		t.Fatalf("expected no error, got %+v", err)
	}
	if data.Name != "x" || data.Count != 2 {
		t.Fatalf("unexpected data %+v", *data)
	}
}

func TestBodyNotDestroyedOnSuccess(t *testing.T) {
	payload := `{"name":"x"}`
	c, _ := doBody(t, payload, int64(len(payload)), true)

	err, _, data := GetRequestData[reqWithURI, optionalDTO](c)
	if err != nil {
		t.Fatalf("unexpected error: %+v", err)
	}
	if data.Name != "x" {
		t.Fatalf("lost data: %+v", *data)
	}
}

func TestPointerRequiredNoBody(t *testing.T) {
	c, _ := doBody(t, "", 0, false)
	err, _, _ := GetRequestData[reqWithURI, pointerDTO](c)
	if err == nil || err.Code != 422 {
		t.Fatalf("expected 422 for required pointer field with empty body, got %+v", err)
	}

	payload := `{"value":"ok"}`
	c2, _ := doBody(t, payload, int64(len(payload)), true)
	err2, _, data := GetRequestData[reqWithURI, pointerDTO](c2)
	if err2 != nil {
		t.Fatalf("unexpected error: %+v", err2)
	}
	if data.Value == nil || *data.Value != "ok" {
		t.Fatalf("unexpected data: %+v", data)
	}
}

func TestMalformedBody(t *testing.T) {
	payload := `{"name":`
	c, _ := doBody(t, payload, int64(len(payload)), true)
	err, _, _ := GetRequestData[reqWithURI, optionalDTO](c)
	if err == nil || err.Code != 422 {
		t.Fatalf("expected 422 for malformed json, got %+v", err)
	}
}

func TestMissingURIParam(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/x", nil)
	r.Body = io.NopCloser(bytes.NewReader([]byte("{}")))
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = r
	err, _, _ := GetRequestData[reqWithURI, optionalDTO](ctx)
	if err == nil || err.Code != 400 {
		t.Fatalf("expected 400 for missing uri param, got %+v", err)
	}
}
