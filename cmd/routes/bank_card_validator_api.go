package routes

import (
	"FengHuoLun/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func BankCardValidator(router *gin.Engine) {
	public := router.Group("/api")
	{
		public.GET("/card", func(c *gin.Context) {
			query := c.Query("id")

			if query == "" {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "查询参数不能为空",
				})
				return
			}

			scraper, err := services.ValidateBankCard(query)

			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": err.Error(),
				})
				return
			}

			c.JSON(http.StatusOK, scraper)

		})
	}
}
