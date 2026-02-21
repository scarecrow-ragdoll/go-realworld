package main

import (
	"fmt"
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/scarecrow-ragdoll/go-realworld/internal/articles/delivery"
)

func main() {
	r := gin.Default()
	articleHandler := &delivery.ArticleHandler{}
	api := r.Group("/api")
	{
		api.GET("/articles/:slug", articleHandler.GetArticle)
	}
	r.Run()
}
