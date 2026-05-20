package api

import (
	"gateway/basic/config"
	"gateway/handler/request"
	pb "gateway/proto/home"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {
	var form request.Register
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  400,
			"msg":   "参数缺失",
			"error": err.Error(),
		})
		return
	}
	resp, err := config.ServerClient.Register(c, &pb.RegisterReq{
		Username: form.Username,
		Password: form.Password,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  400,
			"msg":   "注册失败",
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "注册成功",
		"data": resp,
	})
}
