package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	engine := gin.Default()

	{
		g1 := engine.Group("/v1")
		g1.POST("/join", join)
		g1.POST("/send")
	}

	if err := engine.Run("127.0.0.1:5678"); err != nil {

	}
}

func join(gin.HandlerFunc) (ctx *gin.Context) {
}
