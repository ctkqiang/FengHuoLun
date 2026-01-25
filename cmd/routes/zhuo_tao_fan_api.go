package routes

import (
	"FengHuoLun/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterZhuoTaoFanRoutes 注册“捉逃犯”相关路由
// 本函数在传入的 gin.Engine 实例上挂载一组 RESTful 接口，供前端/客户端调用。
// 目前仅提供一个 GET 接口：/api/tongjifan，用于根据关键字查询逃犯统计信息。
//
// 使用示例（curl）：
//
//	正常查询：
//	   curl -X GET "http://localhost:8080/api/tongjifan?id=<身份证号码>"
//	缺少查询参数（将返回 400 Bad Request）：
//	   curl -X GET "http://localhost:8080/api/tongjifan"
//
// 返回说明：
//   - 200 OK：查询成功，返回逃犯列表 JSON。
//   - 400 Bad Request：query 参数为空。
//   - 500 Internal Server Error：后端抓取或解析出错，返回具体错误信息。
func RegisterZhuoTaoFanRoutes(router *gin.Engine) {

	public := router.Group("/api")
	{

		public.GET("/tongjifan", func(c *gin.Context) {

			id := c.Query("id")
			name := c.Query("name")

			if id == "" && name == "" {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "查询参数（id 或 name）不能为空",
				})
				return
			}

			if id != "" && !services.ValidateID(id) {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "请输入正确的身份证号码",
				})
				return
			}

			scraper := services.ZhuaTaoFanChaxun()

			results, err := services.Search(scraper, id, name)
			if err != nil {

				c.JSON(http.StatusInternalServerError, gin.H{
					"error": err.Error(),
				})
				return
			}

			c.JSON(http.StatusOK, results)
		})

	}
}
