package routes

import (
	"FengHuoLun/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetCompanyDetails 获取公司详情接口
// @Summary 获取天眼查公司详情
// @Description 通过公司名称获取从天眼查抓取的详细公司信息，包括工商信息、联系方式等
// @Tags 天眼查接口
// @Accept json
// @Produce json
// @Param name query string true "公司名称"
// @Success 200 {object} model.TianYanChaResponse "成功获取公司数据"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 500 {object} map[string]string "服务器内部错误"
// @Router /api/company [get]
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
