package main

import (
	"testing"
)

func TestURLShortener_Shorten(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"Невалидный URL", "not-a-url", true},
		{"Валидный URL", "https://test.ru/query?=1", false},
		{"Не HTTP/HTTPS URL", "test.ru", true},
		{"Пустой URL", "", true},
	}

	shortener := NewURLShortener()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortID, err := shortener.Shorten(tt.url)

			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && len(shortID) < 6 {
				t.Errorf("короткий ID слишком короткий: %s", shortID)
				return
			}

			if !tt.wantErr && len(shortID) > 8 {
				t.Errorf("короткий ID слишком длинный: %s", shortID)
				return
			}
		})
	}
}

func TestURLShortener_isValidUrl(t *testing.T) {
	tests := []struct {
		name      string
		url       string
		wantValid bool
	}{
		{"Валидный HTTP", "http://test.ru", true},
		{"Валидный HTTPS", "https://test.ru", true},
		{"Не HTTP/HTTPS URL", "test.ru", false},
		{"Неккоректный URL", "not-url", false},
		{"Пустой URL", "", false},
		{"Только протокол", "https://", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid := isValidURL(tt.url)

			if valid != tt.wantValid {
				t.Errorf("ошибка с url: %s, got: %v, want: %v", tt.url, valid, tt.wantValid)
			}
		})
	}
}

func TestURLShortener_GetOriginal(t *testing.T) {
	tests := []struct {
		name        string
		shortID     string
		originalURL string
		wantErr     bool
	}{
		{"Пустой ShortID", "", "", true},
		{"Несуществующий ShortID", "asd", "", true},
		{"Существующий ShortID и Original", "abc1234", "http://test.ru", false},
	}

	shortener := NewURLShortener()
	shortener.urls["abc1234"] = "http://test.ru"
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, err := shortener.GetOriginal(tt.shortID)

			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if value != tt.originalURL {
				t.Errorf("ошибка = %v, want %v", value, tt.originalURL)
			}
		})
	}
}
