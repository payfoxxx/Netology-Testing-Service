package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"sync"
)

type URLShortener struct {
	urls map[string]string
	mu   sync.RWMutex
}

func NewURLShortener() *URLShortener {
	return &URLShortener{
		urls: make(map[string]string),
	}
}

var (
	ErrEmptyShortID      = errors.New("Пустой shortID")
	ErrNotFoundByShortID = errors.New("URL не найден")
)

func (us *URLShortener) Shorten(originalURL string) (string, error) {
	if !isValidURL(originalURL) {
		return "", fmt.Errorf("Неверный URL")
	}

	us.mu.Lock()
	defer us.mu.Unlock()
	shortID := generateShortID()

	us.urls[shortID] = originalURL
	return shortID, nil
}

func (us *URLShortener) GetOriginal(shortID string) (string, error) {
	if shortID == "" {
		return "", ErrEmptyShortID
	}

	us.mu.RLock()
	defer us.mu.RUnlock()
	value, ok := us.urls[shortID]
	if !ok {
		return "", ErrNotFoundByShortID
	}
	return value, nil
}

func isValidURL(urlString string) bool {
	u, err := url.ParseRequestURI(urlString)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func generateShortID() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(8-6))
	length := n.Int64() + 6
	buffer := make([]byte, length)
	rand.Read(buffer)
	return base64.URLEncoding.EncodeToString(buffer)[:length]
}
