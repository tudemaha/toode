package controllers

import (
	"github.com/tudemaha/toode/internal/gui/repository"
	"github.com/tudemaha/toode/internal/shortener/controller"
	"github.com/tudemaha/toode/internal/shortener/service"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func InitializeControllers(db *mongo.Database) {
	// collectionRepositoryImpl := repository.NewCollectionRepo(db)
	redirectionRepositoryImpl := repository.NewRedirectionRepo(db)

	shortenerServiceImpl := service.NewShortenerService(redirectionRepositoryImpl)

	shortenerControllerImpl := controller.NewShortenerController(shortenerServiceImpl)
	shortenerControllerImpl.InitializeController()
}
