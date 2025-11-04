package server

import (
	"github.com/gofiber/fiber/v2"

	"sitpin-go/internal/database"
)

type FiberServer struct {
	*fiber.App

	db database.Service
}

func New() *FiberServer {
	server := &FiberServer{
		App: fiber.New(fiber.Config{
			ServerHeader: "sitpin-go",
			AppName:      "sitpin-go",
		}),

		db: database.New(),
	}

	return server
}
