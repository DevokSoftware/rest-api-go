package service

import (
	"errors"
	"math/rand"
	"time"

	"url-shortener/internal/repository"
)

type URLService struct {
	repo *repository.URLRepository
}

func NewURLService(repo *repository.URLRepository) *URLService {
	return &URLService{repo: repo}
}

func (s *URLService) CreateShortURL(longURL string) (string, error) {
	if longURL == "" {
		return "", errors.New("empty URL")
	}

	code := generateCode(6)
	err := s.repo.Save(longURL, code)
	if err != nil {
		return "", err
	}

	return "https://short.ly/" + code, nil
}

func (s *URLService) GetLongURL(code string) (string, error) {
	return s.repo.Find(code)
}

// Example short code generator
func generateCode(length int) string {
	rand.Seed(time.Now().UnixNano())
	chars := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	code := make([]rune, length)
	for i := range code {
		code[i] = chars[rand.Intn(len(chars))]
	}
	return string(code)
}
