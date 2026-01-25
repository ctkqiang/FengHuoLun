package routes

import (
	"FengHuoLun/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetChaHaoBa(router *gin.Engine) {

	public := router.Group("/api")
	{
		public.GET("/scamcheck", func(c *gin.Context) {

			phone := c.Query("phone")

			if phone == "" {
				c.JSON(http.StatusBadRequest, gin.H{
					"status_code": http.StatusInternalServerError,
					"error":       "查询参数(id 或 name)不能为空",
				})
				return
			}

			results, err := services.GetPhoneNumberDetails(phone)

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
