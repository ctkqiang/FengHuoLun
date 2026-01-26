package routes

import (
	"FengHuoLun/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetLaoLaiDetails(router *gin.Engine) {
	public := router.Group("/api")
	{
		// GetLaoLaiDetails 查询证券期货市场失信记录
		// @Summary 查询证券期货市场失信记录
		// @Description 根据姓名或身份证号查询证监会发布的失信人员（老赖）详细信息
		// @Tags 失信查询
		// @Accept json
		// @Produce json
		// @Param name query string true "姓名或身份证号"
		// @Success 200 {array} model.ChinaSecuritiesRegulationCommisionResponse "查询成功"
		// @Failure 400 {object} map[string]interface{} "请求参数错误"
		// @Failure 500 {object} map[string]interface{} "服务器内部错误"
		// @Router /laolai [get]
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
