package controllers

import (
	guiController "github.com/tudemaha/toode/internal/gui/controller"
	"github.com/tudemaha/toode/internal/gui/repository"
	guiService "github.com/tudemaha/toode/internal/gui/service"
	shortenerController "github.com/tudemaha/toode/internal/shortener/controller"
	shortenerService "github.com/tudemaha/toode/internal/shortener/service"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func InitializeControllers(db *mongo.Database) {
	collectionRepositoryImpl := repository.NewCollectionRepo(db)
	redirectionRepositoryImpl := repository.NewRedirectionRepo(db)

	collectionServiceImpl := guiService.NewCollectionRepository(collectionRepositoryImpl, redirectionRepositoryImpl)
	redirectionServiceImpl := guiService.NewRedirectionService(redirectionRepositoryImpl)
	shortenerServiceImpl := shortenerService.NewShortenerService(redirectionRepositoryImpl)

	guiControllerImpl := guiController.NewGUIController(collectionServiceImpl, redirectionServiceImpl)
	guiControllerImpl.InitializeController()

	shortenerControllerImpl := shortenerController.NewShortenerController(shortenerServiceImpl)
	shortenerControllerImpl.InitializeController()
}
