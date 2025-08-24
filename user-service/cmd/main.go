package main

import (
	"fmt"
	"log"


	"github.com/gin-gonic/gin"
	"github.com/levii0203/faculty-review/user-service/internal/handler"
	"github.com/levii0203/faculty-review/user-service/pkg/middleware/cors"
)

const (
	PORT = 3000
)



func main() {
	gin.ForceConsoleColor()

	gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(cors.CORSMiddleware())

	router.GET("/",handler.PlaygroundHandler())
    router.POST("/query",handler.GraphqlHandler())

	log.Fatal(router.Run(fmt.Sprintf(":%d", PORT)))
}