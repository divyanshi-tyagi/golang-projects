package main

import (
	"context"
	"fmt"
	"log"
	"todo-app/config"
	"todo-app/cron"
	"todo-app/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	//load the configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	//connect PostgreSQL
	err = config.ConnectPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}
	//print success message
	log.Println("PostgreSQL connected successfully!")

	//connect mongoDB
	err = config.ConnectMongo(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer config.MongoClient.Disconnect(context.Background())
	log.Println("MongoDB connected")

	//connect redis
	err = config.ConnectRedis(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer config.RedisClient.Close()
	log.Println("Redis connected successfully")

	//start cron scheduler
	cron.StartScheduler(config.DB)

	//create gin router
	router := gin.Default()

	//register all routes'
	routes.RegisterRoutes(router, config.DB, cfg)

	//start server
	address := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server is running on port %d\n", cfg.Server.Port)

	if err := router.Run(address); err != nil {
		log.Fatal(err)
	}

}
