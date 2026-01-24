package routes

import (
	"FengHuoLun/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetCompanyDetails(router *gin.Engine) {
	public := router.Group("/api")
	{
		public.GET("/company", func(c *gin.Context) {
			query := c.Query("name")

			if query == "" {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "查询参数不能为空",
				})
				return
			}

			scraper, err := services.GetCompanyDataFromTianYanCha(query)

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
