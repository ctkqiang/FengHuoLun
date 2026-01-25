package routes

import (
	"FengHuoLun/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetChaHaoBa 手机号诈骗核查接口
// @Summary 手机号诈骗核查
// @Description 根据手机号码查询相关的诈骗标记、归属地及运营商信息
// @Tags 诈骗核查
// @Accept json
// @Produce json
// @Param phone query string true "手机号码"
// @Success 200 {object} model.ChaHaoBa "成功响应"
// @Failure 400 {object} map[string]interface{} "参数错误"
// @Failure 500 {object} map[string]interface{} "服务器错误"
// @Router /api/scamcheck [get]
func GetChaHaoBa(router *gin.Engine) {

	public := router.Group("/api")
	{
		public.GET("/scamcheck", func(c *gin.Context) {

			phone := c.Query("phone")

			if phone == "" {
				c.JSON(http.StatusBadRequest, gin.H{
					"status_code": http.StatusBadRequest,
					"error":       "查询参数(phone)不能为空",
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
