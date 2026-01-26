package routes

import (
	"FengHuoLun/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetLaoLaiDetails(router *gin.Engine) {
	public := router.Group("/api")
	{
		public.GET("/laolai", func(c *gin.Context) {
			name := c.Query("name")

			if name == "" {
				c.JSON(http.StatusBadRequest, gin.H{
					"status_code": http.StatusBadRequest,
					"error":       "查询参数(name)不能为空",
				})
				return
			}

			results, err := services.GetCreditFromUserNameOrIdCard(name)

			if err != nil {

				c.JSON(http.StatusInternalServerError, gin.H{
					"status_code": http.StatusInternalServerError,
					"error":       err.Error(),
				})
				return
			}

			c.JSON(http.StatusOK, results)
		})
	}
}
