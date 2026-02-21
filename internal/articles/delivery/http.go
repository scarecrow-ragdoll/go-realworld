package delivery

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/scarecrow-ragdoll/go-realworld/internal/domain"
)

type ArticleHandler struct {}

func (h *ArticleHandler) GetArticle(c *gin.Context) {
	slug := c.Params("slug")
	article := domain.Article{
		Title: "Leart Gin",
		Slug: slug,
		Body: "Gis is a framework",
	}
	c.JSON(http.StatusOK, article)
}