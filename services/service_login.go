package services

import (
	"panel_backend/global"
	"panel_backend/models"
	"panel_backend/repository"
	"panel_backend/utils/jwts"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func Login(c *gin.Context) {
	// 登录
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil || user.Username == "" || user.Password == "" {
		c.JSON(400, gin.H{
			"code": 400,
			"msg":  "用户名或密码不能为空",
		})
		return
	}
	if global.UserCount == 1 {
		// 查询用户
		repositoryUser, err := repository.GetUserByUsername(user.Username)
		if err != nil {
			global.Log.Error("无此用户", err)
			c.JSON(401, gin.H{
				"code": 401,
				"msg":  "无此用户",
			})
			return
		} else if bcrypt.CompareHashAndPassword([]byte(repositoryUser.Password), []byte(user.Password)) != nil {
			global.Log.Errorf("用户[%s]登录密码错误", user.Username)
			c.JSON(401, gin.H{
				"code": 401,
				"msg":  "登录密码错误",
			})
			return
		}
		claims := jwts.UserClaims{
			Username: user.Username,
			UserID:   1,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),
			},
		}
		tokenString := jwts.GenerateToken(claims)
		c.Header("panel-token", tokenString)
		global.Log.Debugf("[%s]登录成功\n", user.Username)
		c.JSON(200, gin.H{
			"code": 200,
			"msg":  "登录成功",
		})
	} else if global.UserCount == 0 {
		// 对密码进行 bcrypt 哈希后创建用户
		hashedPwd, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			global.Log.Error("密码加密失败", err)
			c.JSON(500, gin.H{
				"code": 500,
				"msg":  "创建用户失败",
			})
			return
		}
		user.Password = string(hashedPwd)
		err = repository.CreateUser(user)
		if err != nil {
			global.Log.Error("创建用户失败", err)
			c.JSON(401, gin.H{
				"code": 401,
				"msg":  "创建用户失败",
			})
			return
		}
		claims := jwts.UserClaims{
			Username: user.Username,
			UserID:   1,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * time.Hour)),
			},
		}
		tokenString := jwts.GenerateToken(claims)
		c.Header("panel-token", tokenString)
		c.JSON(200, gin.H{
			"code": 200,
			"msg":  "注册成功",
		})
		global.UserCount = 1
		global.Log.Debugf("[%s]注册成功，当前用户数量: %d\n", user.Username, global.UserCount)
	} else {
		global.Log.Error("用户数量异常", global.UserCount)
		c.JSON(401, gin.H{
			"code": 401,
			"msg":  "系统错误,用户数量异常",
		})
		return
	}
}
