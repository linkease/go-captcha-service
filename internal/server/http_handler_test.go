package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestHTTPDragDefaultRoundTripAndStatus(t *testing.T) {
	svcCtx := newServerContextForTest(t)
	handlers := NewHTTPHandlers(svcCtx)
	createdRecorder := httptest.NewRecorder()
	handlers.GetDataHandler(createdRecorder, httptest.NewRequest(http.MethodGet, "/api/v1/public/get-data?id=drag-default", nil))
	if createdRecorder.Code != http.StatusOK {
		t.Fatalf("unexpected create status %d: %s", createdRecorder.Code, createdRecorder.Body.String())
	}
	var created struct {
		Code int `json:"code"`
		Data struct {
			CaptchaKey        string `json:"captcha_key"`
			MasterImageBase64 string `json:"master_image_base64"`
			ThumbImageBase64  string `json:"thumb_image_base64"`
			MasterWidth       int    `json:"master_width"`
			MasterHeight      int    `json:"master_height"`
		} `json:"data"`
	}
	if err := json.Unmarshal(createdRecorder.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Code != http.StatusOK || created.Data.CaptchaKey == "" || created.Data.MasterImageBase64 == "" || created.Data.ThumbImageBase64 == "" || created.Data.MasterWidth <= 0 || created.Data.MasterHeight <= 0 {
		t.Fatalf("incomplete drag response: %+v", created)
	}

	body, err := json.Marshal(map[string]string{
		"id": "drag-default", "captchaKey": created.Data.CaptchaKey,
		"value": answerForServerSlideCaptcha(t, svcCtx, created.Data.CaptchaKey),
	})
	if err != nil {
		t.Fatal(err)
	}
	checkedRecorder := httptest.NewRecorder()
	handlers.CheckDataHandler(checkedRecorder, httptest.NewRequest(http.MethodPost, "/api/v1/public/check-data", bytes.NewReader(body)))
	var checked map[string]interface{}
	if err := json.Unmarshal(checkedRecorder.Body.Bytes(), &checked); err != nil {
		t.Fatal(err)
	}
	if checkedRecorder.Code != http.StatusOK || checked["data"] != "ok" {
		t.Fatalf("correct drag answer was rejected: %d %v", checkedRecorder.Code, checked)
	}

	statusRecorder := httptest.NewRecorder()
	handlers.CheckStatusHandler(statusRecorder, httptest.NewRequest(http.MethodGet, "/api/v1/public/check-status?captchaKey="+created.Data.CaptchaKey, nil))
	var status map[string]interface{}
	if err := json.Unmarshal(statusRecorder.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status["data"] != "ok" {
		t.Fatalf("successful drag status was not retained: %v", status)
	}
}

func TestHTTPDragDefaultFailureIsTerminal(t *testing.T) {
	svcCtx := newServerContextForTest(t)
	handlers := NewHTTPHandlers(svcCtx)
	createdRecorder := httptest.NewRecorder()
	handlers.GetDataHandler(createdRecorder, httptest.NewRequest(http.MethodGet, "/api/v1/public/get-data?id=drag-default", nil))
	var created struct {
		Data struct {
			CaptchaKey string `json:"captcha_key"`
		} `json:"data"`
	}
	if err := json.Unmarshal(createdRecorder.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	check := func(value string) string {
		body, err := json.Marshal(map[string]string{"id": "drag-default", "captchaKey": created.Data.CaptchaKey, "value": value})
		if err != nil {
			t.Fatal(err)
		}
		recorder := httptest.NewRecorder()
		handlers.CheckDataHandler(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/public/check-data", bytes.NewReader(body)))
		var response map[string]interface{}
		if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		return response["data"].(string)
	}
	if got := check("-100,-100"); got != "failure" {
		t.Fatalf("invalid drag proof = %q", got)
	}
	if got := check(answerForServerSlideCaptcha(t, svcCtx, created.Data.CaptchaKey)); got != "failure" {
		t.Fatalf("terminal failed challenge was accepted: %q", got)
	}
}

func TestHTTPCaptchaFractionalCoordinatesAndInvalidProof(t *testing.T) {
	for _, captchaID := range []string{"drag-default", "click-default-ch"} {
		t.Run(captchaID, func(t *testing.T) {
			svcCtx := newServerContextForTest(t)
			handlers := NewHTTPHandlers(svcCtx)
			create := func() (string, string) {
				t.Helper()
				created := httptest.NewRecorder()
				handlers.GetDataHandler(created, httptest.NewRequest(http.MethodGet, "/api/v1/public/get-data?id="+captchaID, nil))
				if created.Code != http.StatusOK {
					t.Fatalf("create status = %d", created.Code)
				}
				var response struct {
					Data struct {
						CaptchaKey string `json:"captcha_key"`
					} `json:"data"`
				}
				if err := json.Unmarshal(created.Body.Bytes(), &response); err != nil {
					t.Fatal(err)
				}
				if response.Data.CaptchaKey == "" {
					t.Fatal("missing captcha key")
				}
				answer := answerForServerSlideCaptcha(t, svcCtx, response.Data.CaptchaKey)
				if captchaID == "click-default-ch" {
					answer = answerForServerCaptcha(t, svcCtx, response.Data.CaptchaKey)
				}
				return response.Data.CaptchaKey, answer
			}
			check := func(key, value string) string {
				t.Helper()
				body, err := json.Marshal(map[string]string{"id": captchaID, "captchaKey": key, "value": value})
				if err != nil {
					t.Fatal(err)
				}
				checked := httptest.NewRecorder()
				handlers.CheckDataHandler(checked, httptest.NewRequest(http.MethodPost, "/api/v1/public/check-data", bytes.NewReader(body)))
				if checked.Code != http.StatusOK {
					t.Fatalf("check status = %d", checked.Code)
				}
				var response struct {
					Data string `json:"data"`
				}
				if err := json.Unmarshal(checked.Body.Bytes(), &response); err != nil {
					t.Fatal(err)
				}
				return response.Data
			}

			key, answer := create()
			parts := strings.Split(answer, ",")
			parts[0] += ".5"
			if result := check(key, strings.Join(parts, ",")); result != "ok" {
				t.Fatalf("fractional coordinate rejected: %s", result)
			}

			key, answer = create()
			parts = strings.Split(answer, ",")
			parts[0] = "NaN"
			if result := check(key, strings.Join(parts, ",")); result != "failure" {
				t.Fatalf("malformed coordinate accepted: %s", result)
			}
			if result := check(key, answer); result != "failure" {
				t.Fatalf("failed challenge was reused: %s", result)
			}
		})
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
