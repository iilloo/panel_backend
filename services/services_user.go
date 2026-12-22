package services

import (
	"panel_backend/global"
	"panel_backend/models"
	"panel_backend/repository"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type DeleteAccountRequest struct {
	Username string `json:"username" binding:"required"`
}

func DeleteUser(c *gin.Context) {
	var request DeleteAccountRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{
			"code": 400,
			"msg":  "请求参数错误",
		})
		return
	}
	userName := request.Username
	global.Log.Infof("删除用户[%s]\n", userName)
	if err := repository.DeleteUserByName(userName); err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "删除用户失败",
		})
		return
	}
	if global.UserCount > 0 {
		global.UserCount--
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "删除用户成功",
	})
}

func GetUserName(c *gin.Context) {
	var users []models.User
	var err error
	if users, err = repository.GetUserList(); err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "服务器获取用户信息失败",
		})
		return
	}
	if len(users) == 0 {
		c.JSON(404, gin.H{
			"code": 404,
			"msg":  "用户不存在",
		})
		return
	}
	userName := users[0].Username
	c.JSON(200, gin.H{
		"code":     200,
		"userName": userName,
	})
}

type modifyPassword struct {
	NowPassword string `json:"nowPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required"`
}

func ModifyPassword(c *gin.Context) {
	var passwordInfo modifyPassword
	if err := c.ShouldBindJSON(&passwordInfo); err != nil {
		c.JSON(400, gin.H{
			"code": 400,
			"msg":  "请求参数错误",
		})
		return
	}
	nowpwd := passwordInfo.NowPassword
	newpwd := passwordInfo.NewPassword
	var users []models.User
	var err error
	if users, err = repository.GetUserList(); err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "服务器获取用户信息失败",
		})
		return
	}
	if len(users) == 0 {
		c.JSON(404, gin.H{
			"code": 404,
			"msg":  "用户不存在",
		})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(users[0].Password), []byte(nowpwd)) != nil {
		c.JSON(400, gin.H{
			"code": 400,
			"msg":  "现有用户密码输入错误",
		})
		return
	}
	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(newpwd), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "服务器加密新密码时发生错误",
		})
		return
	}
	user := users[0]
	user.Password = string(hashedPwd)
	if err := repository.UpdateUser(user); err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "服务器更新用户密码时发生错误",
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "更新密码成功",
	})
}
