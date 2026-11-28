package controllers

import (
	"log"
	"os"
	"time"

	"github.com/tudemaha/toode/internal/auth"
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

	username := os.Getenv("ADMIN_USERNAME")
	password := os.Getenv("ADMIN_PASSWORD")
	if username == "" {
		log.Fatalf("ERROR: ADMIN_USERNAME is not set")
	}
	if password == "" {
		log.Fatalf("ERROR: ADMIN_PASSWORD is not set")
	}
	authManager := auth.NewManager(username, password, 7*24*time.Hour)

	collectionServiceImpl := guiService.NewCollectionRepository(collectionRepositoryImpl, redirectionRepositoryImpl)
	redirectionServiceImpl := guiService.NewRedirectionService(redirectionRepositoryImpl)
	shortenerServiceImpl := shortenerService.NewShortenerService(redirectionRepositoryImpl)

	guiControllerImpl := guiController.NewGUIController(collectionServiceImpl, redirectionServiceImpl, authManager)
	guiControllerImpl.InitializeController()

	shortenerControllerImpl := shortenerController.NewShortenerController(shortenerServiceImpl)
	shortenerControllerImpl.InitializeController()
}
