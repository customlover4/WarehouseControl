package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"warehouse/internal/entities/response"

	"github.com/golang-jwt/jwt/v4"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

func authenticateJWT(jwtSecret []byte) ginext.HandlerFunc {
	return func(ctx *ginext.Context) {
		authCookie, err := ctx.Cookie("token")
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, response.Error(
				"can't find authorization token",
			))
			ctx.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authCookie, "Bearer ")
		if tokenString == authCookie {
			ctx.JSON(http.StatusUnauthorized, response.Error(
				"Bearer token required",
			))
			ctx.Abort()
			return
		}

		claims := &jwt.RegisteredClaims{}
		token, err := jwt.ParseWithClaims(
			tokenString, claims,
			func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf(
						"unexpected signing method: %v", t.Header["alg"],
					)
				}
				return jwtSecret, nil
			},
		)
		if err != nil || !token.Valid {
			if err != nil {
				zlog.Logger.Error().
					Err(fmt.Errorf("%s: %w", "jwt-middleware", err)).Send()
			}
			ctx.JSON(http.StatusUnauthorized, response.Error(
				"wrong token",
			))
			ctx.Abort()
			return
		}

		credentials := strings.Split(claims.Subject, ",")
		if len(credentials) < 3 {
			ctx.JSON(http.StatusUnauthorized, response.Error(
				"wrong token",
			))
			ctx.Abort()
			return
		}
		ctx.Set("username", credentials[0])
		ctx.Set("role", credentials[1])
		ctx.Set("id", credentials[2])
		ctx.Next()
	}
}

func Role(roleCmp int) ginext.HandlerFunc {
	return func(ctx *ginext.Context) {
		roletmp := ctx.Value("role")
		if roletmp == nil {
			ctx.JSON(http.StatusUnauthorized, response.Error(
				"wrong token",
			))
			ctx.Abort()
			return
		}

		roleStr, _ := roletmp.(string)
		role, err := strconv.Atoi(roleStr)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, response.Error(
				"wrong token",
			))
			ctx.Abort()
			return
		}

		if role < roleCmp {
			ctx.JSON(http.StatusUnauthorized, response.Error(
				"you don't have rights",
			))
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}
