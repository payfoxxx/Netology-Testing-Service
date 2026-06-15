package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
)

type ShortenRequest struct {
	Url string `json:"url"`
}

type ShortenResponse struct {
	ShortUrl    string `json:"short_url"`
	OriginalUrl string `json:"original_url"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func ShortenHandler(shortener *URLShortener) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			var reqBody ShortenRequest
			if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
				writeError(w, http.StatusBadRequest, fmt.Errorf("Неверный JSON"))
				return
			}

			shortID, err := shortener.Shorten(reqBody.Url)

			if err != nil {
				writeError(w, http.StatusBadRequest, err)
				return
			}

			writeJSON(w, ShortenResponse{ShortUrl: shortID, OriginalUrl: reqBody.Url}, http.StatusCreated)
		default:
			writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("Метод не поддерживается"))
		}
	}
}

func RedirectHandler(shortener *URLShortener) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			shortID := r.URL.Path[1:]
			origianlUrl, err := shortener.GetOriginal(shortID)
			if err != nil {
				switch {
				case errors.Is(err, ErrEmptyShortID):
					writeError(w, http.StatusBadRequest, err)
				case errors.Is(err, ErrNotFoundByShortID):
					writeError(w, http.StatusNotFound, err)
				default:
					writeError(w, http.StatusInternalServerError, err)
				}
				return
			}
			http.Redirect(w, r, origianlUrl, http.StatusFound)
		default:
			writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("Метод не поддерживается"))
		}
	}
}

func main() {
	mux := http.NewServeMux()
	us := NewURLShortener()
	mux.HandleFunc("/shorten", ShortenHandler(us))

	mux.HandleFunc("/", RedirectHandler(us))

	log.Println("Server is listening on :8088")
	log.Fatal(http.ListenAndServe(":8088", mux))
}

func writeError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
}

func writeJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
