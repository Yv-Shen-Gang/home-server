package router

import (
	"gateway/handler/api"

	"github.com/gin-gonic/gin"
)

func Router(r *gin.Engine) {
	r.POST("/register", api.Register)
}
