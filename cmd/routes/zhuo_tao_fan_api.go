package routes

import (
	"FengHuoLun/internal/database"
	"FengHuoLun/internal/model"
	"FengHuoLun/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RegisterZhuoTaoFanRoutes 注册逃犯查询路由
// @Summary 查询逃犯统计信息
// @Description 根据身份证号或姓名查询逃犯统计信息，支持身份证号合法性校验
// @Tags 卓涛反查接口
// @Accept json
// @Produce json
// @Param id query string false "身份证号码"
// @Param name query string false "姓名"
// @Success 200 {array} model.Response "成功获取查询结果"
// @Failure 400 {object} map[string]string "请求参数错误（参数缺失或身份证格式错误）"
// @Failure 500 {object} map[string]string "服务器内部错误"
// @Router /api/tongjifan [get]
func RegisterZhuoTaoFanRoutes(router *gin.Engine, db *gorm.DB) {

	public := router.Group("/api")
	{

		public.GET("/tongjifan", func(c *gin.Context) {

			id := c.Query("id")
			name := c.Query("name")

			if id == "" && name == "" {
				c.JSON(http.StatusBadRequest, gin.H{
					"status_code": http.StatusInternalServerError,
					"error":       "查询参数(id 或 name)不能为空",
				})
				return
			}

			if id != "" && !services.ValidateID(id) {
				c.JSON(http.StatusBadRequest, gin.H{
					"status_code": http.StatusInternalServerError,
					"error":       "请输入正确的身份证号码",
				})
				return
			}

			scraper := services.ZhuaTaoFanChaxun()

			results, err := services.Search(scraper, id, name)
			if err != nil {

				c.JSON(http.StatusInternalServerError, gin.H{
					"status_code": http.StatusInternalServerError,
					"error":       err.Error(),
				})
				return
			}

			go func(res []model.Response) {
				for _, r := range res {
					person := r
					if err := database.UpsertResponse(db, &person); err != nil {
						continue
					}
				}
			}(results)

			c.JSON(http.StatusOK, results)
		})

	}
}
