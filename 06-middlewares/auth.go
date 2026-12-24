package middlewares

import (
	"errors"
	"strings"
	"web_app/03-dao/redis"
	pkg "web_app/07-pkg"
	"web_app/07-pkg/jwt"

	"github.com/gin-gonic/gin"
	goreredis "github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// token认证中间件

const ContextUserIDKey = "userID"

func JWTAuthMiddleware() func(c *gin.Context) {
	return func(c *gin.Context) {
		// token形式: Authorization: Bearer ......
		authHeader := c.Request.Header.Get("Authorization")
		if authHeader == "" {
			pkg.ResponseError(c, pkg.CodeNeedLogin) //没有登陆导致没有请求参数
			c.Abort()
			return
		}
		// 按照空格分隔校验格式
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			pkg.ResponseError(c, pkg.CodeInvalidToken)
			c.Abort()
			return
		}
		mc, err := jwt.ParseToken(parts[1]) // 无效token
		if err != nil {
			pkg.ResponseError(c, pkg.CodeInvalidToken)
			c.Abort()
			return
		}

		// 挤下线校验
		// 拿到本次请求中redis中有效的token
		curToken, err := redis.GetLoginToken(mc.UserId)
		if err != nil {
			if errors.Is(err, goreredis.Nil) {
				// 未登录/登录态已过期
				pkg.ResponseError(c, pkg.CodeInvalidToken)
			} else {
				// Redis 故障不能当作 token 无效,否则会误导客户端重新登录
				zap.L().Error("redis.GetLoginToken failed", zap.Error(err))
				pkg.ResponseError(c, pkg.CodeServerBusy)
			}
			c.Abort()
			return
		}
		if curToken != parts[1] {
			// token不同(账号已在别处登录,原先token被挤掉了)
			pkg.ResponseError(c, pkg.CodeInvalidToken)
			c.Abort()
			return
		}
		// 接收到
		c.Set(ContextUserIDKey, mc.UserId)
		c.Next()
	}
}
