package service

type ShortenerService interface {
	GetRedirection(shortURL string) (*string, error)
}
