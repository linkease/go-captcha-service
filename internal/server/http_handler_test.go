package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPHealthHandler(t *testing.T) {
	handlers := NewHTTPHandlers(newServerContextForTest(t))
	recorder := httptest.NewRecorder()
	handlers.HealthStatusHandler(recorder, httptest.NewRequest(http.MethodGet, "/status/health", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", recorder.Code)
	}
	var response map[string]interface{}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response["code"] != float64(http.StatusOK) || response["message"] != "success" {
		t.Fatalf("unexpected response: %v", response)
	}
}

func TestHTTPCaptchaRoundTrip(t *testing.T) {
	svcCtx := newServerContextForTest(t)
	handlers := NewHTTPHandlers(svcCtx)
	createdRecorder := httptest.NewRecorder()
	handlers.GetDataHandler(createdRecorder, httptest.NewRequest(http.MethodGet, "/api/v1/public/get-data?id=click-default-ch", nil))
	if createdRecorder.Code != http.StatusOK {
		t.Fatalf("unexpected create status %d: %s", createdRecorder.Code, createdRecorder.Body.String())
	}
	var created struct {
		Data struct {
			CaptchaKey string `json:"captcha_key"`
		} `json:"data"`
	}
	if err := json.Unmarshal(createdRecorder.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Data.CaptchaKey == "" {
		t.Fatal("captcha key is empty")
	}

	body, err := json.Marshal(map[string]string{
		"id": "click-default-ch", "captchaKey": created.Data.CaptchaKey,
		"value": answerForServerCaptcha(t, svcCtx, created.Data.CaptchaKey),
	})
	if err != nil {
		t.Fatal(err)
	}
	checkedRecorder := httptest.NewRecorder()
	handlers.CheckDataHandler(checkedRecorder, httptest.NewRequest(http.MethodPost, "/api/v1/public/check-data", bytes.NewReader(body)))
	if checkedRecorder.Code != http.StatusOK {
		t.Fatalf("unexpected check status %d: %s", checkedRecorder.Code, checkedRecorder.Body.String())
	}
	var checked map[string]interface{}
	if err := json.Unmarshal(checkedRecorder.Body.Bytes(), &checked); err != nil {
		t.Fatal(err)
	}
	if checked["data"] != "ok" {
		t.Fatalf("correct answer was rejected: %v", checked)
	}
}

func TestHTTPHandlersRejectInvalidRequests(t *testing.T) {
	handlers := NewHTTPHandlers(newServerContextForTest(t))

	missingID := httptest.NewRecorder()
	handlers.GetDataHandler(missingID, httptest.NewRequest(http.MethodGet, "/api/v1/public/get-data", nil))
	if missingID.Code != http.StatusBadRequest {
		t.Fatalf("missing id returned %d", missingID.Code)
	}

	invalidBody := httptest.NewRecorder()
	handlers.CheckDataHandler(invalidBody, httptest.NewRequest(http.MethodPost, "/api/v1/public/check-data", bytes.NewBufferString("invalid")))
	if invalidBody.Code != http.StatusBadRequest {
		t.Fatalf("invalid body returned %d", invalidBody.Code)
	}
}
