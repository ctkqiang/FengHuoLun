package routes

import (
	"FengHuoLun/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetCompanyDetails 注册一个API路由用于获取公司详情
// 路径: /api/company
// 参数:
//   - name: 公司名称查询参数(必填)
//
// 响应:
//   - 成功: 返回从天眼查获取的公司数据
//   - 失败: 返回错误信息(400: 参数缺失, 500: 服务端错误)
//
// 示例:
//
//	curl "http://localhost:8080/api/company?name=某某公司"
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
