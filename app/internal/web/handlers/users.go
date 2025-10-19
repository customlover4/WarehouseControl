package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"time"
	"warehouse/internal/entities/response"
	"warehouse/internal/entities/user"
	"warehouse/internal/service"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

type srvUsers interface {
	CreateUser(u user.User) (uint64, error)
	Login(u user.User) (string, error)
}

func CreateUser(srv srvUsers) ginext.HandlerFunc {
	return func(ctx *ginext.Context) {
		const op = "internal.web.handlers.CreateUser"

		var ur user.UserRequest
		if err := ctx.BindJSON(&ur); err != nil {
			ctx.JSON(http.StatusBadRequest, response.Error(
				"wrong values or types in request json",
			))
			return
		}

		if ur.Username == "" || ur.Password == "" || ur.Email == "" {
			ctx.JSON(http.StatusBadRequest, response.Error(
				"username and password and email is required fields",
			))
			return
		}
		if ur.Role < user.RoleDefault || ur.Role > user.RoleAdmin {
			ctx.JSON(http.StatusBadRequest, response.Error(
				"wrong role value",
			))
			return
		}

		id, err := srv.CreateUser(user.User{
			Username: ur.Username,
			Password: ur.Password,
			Email:    ur.Email,
			Role:     ur.Role,
		})
		if errors.Is(err, service.ErrNotValidData) {
			ctx.JSON(http.StatusBadRequest, response.Error(
				err.Error(),
			))
			return
		} else if errors.Is(err, service.ErrNotUnique) {
			ctx.JSON(http.StatusConflict, response.Error(
				"not unique username",
			))
			return
		} else if err != nil {
			zlog.Logger.Error().Err(fmt.Errorf("%s: %w", op, err)).Send()
			ctx.JSON(http.StatusInternalServerError, response.Error(
				"internal server error",
			))
			return
		}

		ctx.JSON(http.StatusOK, response.OK(id))
	}
}

func Login(srv srvUsers) ginext.HandlerFunc {
	return func(ctx *ginext.Context) {
		const op = "internal.web.handlers.Login"

		var ur user.UserRequest
		if err := ctx.BindJSON(&ur); err != nil {
			ctx.JSON(http.StatusBadRequest, response.Error(
				"wrong values or types in request json",
			))
			return
		}

		if ur.Username == "" || ur.Password == "" {
			ctx.JSON(http.StatusBadRequest, response.Error(
				"username and password is required fields",
			))
			return
		}

		token, err := srv.Login(user.User{
			Username: ur.Username,
			Password: ur.Password,
		})
		if errors.Is(err, service.ErrNotValidData) {
			ctx.JSON(http.StatusBadRequest, response.Error(
				err.Error(),
			))
			return
		} else if errors.Is(err, service.ErrNotFound) {
			ctx.JSON(http.StatusServiceUnavailable, response.Error(
				"cant find",
			))
			return
		} else if err != nil {
			zlog.Logger.Error().Err(fmt.Errorf("%s: %w", op, err)).Send()
			ctx.JSON(http.StatusInternalServerError, response.Error(
				"internal server error",
			))
			return
		}

		ctx.SetCookie(
			"token", token, int(time.Now().Add(time.Hour*3).UnixMilli()),
			"/", "", false, true,
		)

		ctx.JSON(http.StatusOK, response.OK("login success"))
	}
}

func Logout() ginext.HandlerFunc {
	return func(ctx *ginext.Context) {
		const op = "internal.web.handlers.Logout"
		ctx.SetCookie("token", "", -1, "/", "", false, true)
		ctx.JSON(http.StatusOK, "logged out")
	}
}
