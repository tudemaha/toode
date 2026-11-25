package service

import "github.com/tudemaha/toode/internal/gui/repository"

type shortenerServiceImpl struct {
	rr repository.RedirectionRepository
}

func (ss *shortenerServiceImpl) GetRedirection(shortURL string) (*string, error) {
	redirection, err := ss.rr.GetRedirectionByShortenURL(shortURL)
	if err != nil {
		return nil, err
	}

	if err := ss.rr.IncreaseAccessCount(shortURL); err != nil {
		return nil, err
	}

	redirect := redirection.URL
	return &redirect, nil
}

func NewShortenerService(rr repository.RedirectionRepository) ShortenerService {
	return &shortenerServiceImpl{rr: rr}
}
