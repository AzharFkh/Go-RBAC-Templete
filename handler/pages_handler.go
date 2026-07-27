package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetPages(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "public access endpoint",
	})
}

func CreatePages(c *gin.Context) {
	username, _ := c.Get("username")
	c.JSON(http.StatusOK, gin.H{
		"message": "dibuat oleh " + username.(string),
	})
}

func DeletePages(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"message": "article dihapus oleh admin",
		"id":      id,
	})
}
