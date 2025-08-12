package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware 认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    1,
				"message": "缺少认证信息",
			})
			c.Abort()
			return
		}

		// 检查token格式
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    1,
				"message": "认证格式错误",
			})
			c.Abort()
			return
		}

		_ = tokenParts[1] // 暂时不使用token，后续实现JWT验证
		
		// TODO: 这里应该验证JWT token
		// 暂时简化处理，从token中解析用户ID
		// 实际项目中应该使用JWT库验证token
		
		// 示例：假设token包含用户ID信息
		// userID, err := utils.ParseToken(token)
		// if err != nil {
		//     c.JSON(http.StatusUnauthorized, gin.H{
		//         "code": 1,
		//         "message": "token无效",
		//     })
		//     c.Abort()
		//     return
		// }
		
		// 暂时跳过token验证，直接设置一个测试用户ID
		// 实际项目中应该从token中解析
		c.Set("user_id", uint(1)) // 测试用
		
		c.Next()
	}
}
