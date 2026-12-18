package runtime

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"quota-schedule-refresh/internal/store"
)

func TestResourcePageWithoutOpReturnsHTML(t *testing.T) {
	runtime := New(&fakeHost{})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/status", nil)
	runtime.serveHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "inSandbox") {
		t.Fatal("page script does not detect the CPAMP sandbox")
	}
	if strings.Contains(recorder.Header().Get("Content-Type"), "application/json") {
		t.Fatal("bare page request returned JSON")
	}
}

func TestResourcePageOpStatusReturnsJSON(t *testing.T) {
	runtime := New(&fakeHost{})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/v0/resource/plugins/quota-schedule-refresh/status?op=status", nil)
	runtime.serveHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var payload struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode status: %v body=%s", err, recorder.Body.String())
	}
	if payload.Version != pluginVersion {
		t.Fatalf("version = %q", payload.Version)
	}
}

func TestManagementStatusRouteStaysJSON(t *testing.T) {
	runtime := New(&fakeHost{})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/v0/management/quota-schedule-refresh/status", nil)
	runtime.serveHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	if !strings.Contains(recorder.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("content-type = %s", recorder.Header().Get("Content-Type"))
	}
}

func TestResourcePageSaveAndRun(t *testing.T) {
	runtime := New(&fakeHost{})
	runtime.settings = store.New(filepath.Join(t.TempDir(), "settings.json"))

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/status?op=save&settings="+`{"daily_at":"06:30","timezone":"Asia/Shanghai"}`, nil)
	runtime.serveHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("save status = %d, body = %s", recorder.Code, recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodGet, "/status?op=run&auth_ids="+`["missing"]`, nil)
	runtime.serveHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("run status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var payload struct {
		DailyAt string `json:"daily_at"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.DailyAt != "06:30" {
		t.Fatalf("daily_at = %q", payload.DailyAt)
	}
}

func TestHandleManagementForwardsPageOp(t *testing.T) {
	runtime := New(&fakeHost{})
	raw, err := json.Marshal(map[string]any{
		"Method": "GET",
		"Path":   "/v0/resource/plugins/quota-schedule-refresh/status",
		"Query":  map[string][]string{"op": {"auth-files"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var envelope Envelope
	if err := json.Unmarshal(runtime.Handle(context.Background(), "management.handle", raw), &envelope); err != nil {
		t.Fatal(err)
	}
	if !envelope.OK {
		t.Fatalf("envelope = %+v", envelope.Error)
	}
	var result struct {
		StatusCode int    `json:"StatusCode"`
		Body       string `json:"Body"`
	}
	if err := json.Unmarshal(envelope.Result, &result); err != nil {
		t.Fatal(err)
	}
	if result.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", result.StatusCode)
	}
	decoded, err := base64.StdEncoding.DecodeString(result.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(decoded), `"files"`) {
		t.Fatalf("body = %s", decoded)
	}
}
