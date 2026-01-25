package routes

import (
	_ "FengHuoLun/internal/model"
	"FengHuoLun/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func BankCardValidator(router *gin.Engine) {
	public := router.Group("/api")
	{
		public.GET("/card", HandleBankCardValidation)
	}
}

// HandleBankCardValidation 银行卡核验接口
// @Summary 银行卡核验
// @Description 快速校验银行卡合法性，获取发卡行及卡片类型信息
// @Tags 银行卡
// @Accept json
// @Produce json
// @Param id query string true "银行卡号"
// @Success 200 {object} model.CardValidationResponse "成功"
// @Failure 400 {object} map[string]string "参数错误"
// @Failure 500 {object} map[string]string "内部错误"
// @Router /api/card [get]
func HandleBankCardValidation(c *gin.Context) {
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
}
