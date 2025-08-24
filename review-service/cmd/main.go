package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

const PORT = 8081

func main() {
	gin.ForceConsoleColor()

	gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.Run(fmt.Sprintf(":%d",PORT))
}