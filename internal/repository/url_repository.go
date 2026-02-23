package repository

import "errors"

type URLRepository struct {
}

func NewURLRepository() *URLRepository {
	return &URLRepository{}
}

var urlMap = make(map[string]string)

func (r *URLRepository) Save(longURL, code string) error {
	urlMap[code] = longURL
	return nil
}

func (r *URLRepository) Find(code string) (string, error) {
	longURL, ok := urlMap[code]
	if !ok {
		return "", errors.New("not found")
	}
	return longURL, nil
}
