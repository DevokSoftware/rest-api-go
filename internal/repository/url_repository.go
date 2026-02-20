package repository

type URLRepository struct {
}

func NewURLRepository() *URLRepository {
	return &URLRepository{}
}

func (r *URLRepository) Save(longURL, code string) error {
	return nil
}
