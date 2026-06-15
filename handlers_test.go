package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestShortenHandler(t *testing.T) {
	tests := []struct {
		name           string
		body           interface{}
		method         string
		expectedStatus int
		expectedError  string
	}{
		{"Метод не поддерживается", nil, http.MethodGet, http.StatusMethodNotAllowed, "Метод не поддерживается"},
		{"Неверный JSON", `{"url": "}`, http.MethodPost, http.StatusBadRequest, "Неверный JSON"},
		{"Неверный URL", `{"url": "not-url"}`, http.MethodPost, http.StatusBadRequest, "Неверный URL"},
		{"Успешный запрос", `{"url": "http://test.ru"}`, http.MethodPost, http.StatusCreated, ""},
	}

	shortener := NewURLShortener()
	handler := ShortenHandler(shortener)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req *http.Request
			if tt.body != nil {
				body := strings.NewReader(tt.body.(string))
				req = httptest.NewRequest(tt.method, "/shorten", body)
			} else {
				req = httptest.NewRequest(tt.method, "/shorten", nil)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("got status = %d, want = %d", w.Code, tt.expectedStatus)
				return
			}

			if tt.expectedError != "" {
				var errorResponse ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &errorResponse)
				if err != nil {
					t.Errorf("Не удалось распарсить JSON ошибки")
					return
				}
				if errorResponse.Error != tt.expectedError {
					t.Errorf("got error = %v, want = %v", errorResponse.Error, tt.expectedError)
					return
				}
				return
			}

			var res ShortenResponse
			err := json.Unmarshal(w.Body.Bytes(), &res)
			if err != nil {
				t.Errorf("Ошибка отправки JSON ответа")
				return
			}

			var requestBody ShortenRequest
			json.Unmarshal([]byte(tt.body.(string)), &requestBody)
			if res.OriginalUrl != requestBody.Url {
				t.Errorf("Ошибка OriginalURL got = %v, want = %v", res.OriginalUrl, tt.body.(ShortenRequest).Url)
				return
			}

		})
	}
}

func TestRedirectHandler(t *testing.T) {
	tests := []struct {
		name             string
		shortID          string
		method           string
		expectedStatus   int
		expectedError    string
		expectedRedirect string
	}{
		{"Метод не поддерживается", "/test", http.MethodPost, http.StatusMethodNotAllowed, "Метод не поддерживается", ""},
		{"Пустой ShortID", "/", http.MethodGet, http.StatusBadRequest, "Пустой shortID", ""},
		{"Не найден по shortId", "/test", http.MethodGet, http.StatusNotFound, "URL не найден", ""},
		{"Удачный запрос", "/test1234", http.MethodGet, http.StatusFound, "", "http://test.ru"},
	}

	shortener := NewURLShortener()
	shortener.urls["test1234"] = "http://test.ru"
	handler := RedirectHandler(shortener)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.shortID, nil)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("got status = %d, want = %d", w.Code, tt.expectedStatus)
				return
			}

			if tt.expectedError != "" {
				var errorResponse ErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &errorResponse)
				if err != nil {
					t.Errorf("Не удалось распарсить JSON ошибки")
					return
				}
				if errorResponse.Error != tt.expectedError {
					t.Errorf("got error = %v, want = %v", errorResponse.Error, tt.expectedError)
					return
				}
				return
			}

			loc := w.Header().Get("Location")
			if loc != tt.expectedRedirect {
				t.Errorf("Invalid redirect got = %v, want = %v", loc, tt.expectedRedirect)
			}
		})
	}
}
