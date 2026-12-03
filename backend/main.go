package main

import (
	"log"

	"github.com/jmoiron/sqlx"

	"stockflow/backend/config"
	"stockflow/backend/delivery"
	"stockflow/backend/migration"
	"stockflow/backend/repository"
	"stockflow/backend/routing"
	"stockflow/backend/service"
)

func main() {
	config.Init()

	db, err := migration.Connect(config.CFG.DB)
	if err != nil {
		log.Fatal("failed to connect to database: ", err)
	}
	defer db.Close()

	if config.CFG.DB.Migration {
		if err := migration.AutoMigrate(db, "./migration"); err != nil {
			log.Fatal("failed to run migrations: ", err)
		}
		log.Println("database migrations completed successfully")
	}

	repo := initRepository(db)
	svc := initService(repo)
	dlv := initDelivery(svc)

	log.Println("starting server on port:", config.CFG.Server.Port)

	r := routing.NewRoute(config.CFG.Server, dlv)
	r.SetupRoutes()
	r.Run()
}

func initRepository(db *sqlx.DB) *repository.Registry {
	return repository.NewRegistry(db)
}

func initService(repo repository.IRegistry) *service.Registry {
	return service.NewRegistry(repo)
}

func initDelivery(svc service.IRegistry) *delivery.Delivery {
	return delivery.NewDelivery(svc)
}
