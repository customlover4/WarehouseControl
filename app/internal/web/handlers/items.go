package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"warehouse/internal/entities/item"
	"warehouse/internal/entities/response"
	"warehouse/internal/service"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

type itemService interface {
	CreateItem(userID uint64, i item.Item) (uint64, error)
	Item(id uint64) (item.Item, error)
	Items(page int) ([]item.Item, error)
	UpdateItem(userID uint64, i item.Item) error
	DeleteItem(userID, id uint64) error
	History(opts item.Opts, itemID uint64) ([]item.History, error)
	WriteHistory(to io.Writer, history []item.History)
}

func userID(ctx *ginext.Context) (uint64, error) {
	idTmp := ctx.Value("id")
	idStr, _ := idTmp.(string)
	return strconv.ParseUint(idStr, 10, 64)
}

func serviceErr(ctx *ginext.Context, err error, op string) {
	if errors.Is(err, service.ErrNotValidData) {
		ctx.JSON(http.StatusServiceUnavailable, response.Error(
			err.Error(),
		))
	} else if errors.Is(err, service.ErrNotFound) {
		ctx.JSON(http.StatusNotFound, response.Error(
			"not found",
		))
	} else if errors.Is(err, service.ErrNotAffected) {
		ctx.JSON(http.StatusNotFound, response.Error(
			"no one row didn't affected",
		))
		return
	} else if err != nil {
		zlog.Logger.Error().Err(fmt.Errorf("%s: %w", op, err)).Send()
		ctx.JSON(http.StatusInternalServerError, response.Error(
			"internal server error",
		))
	}
}

func CreateItem(srv itemService) ginext.HandlerFunc {
	return func(ctx *ginext.Context) {
		const op = "internal.web.handlers.CreateItem"

		var ir item.ItemRequest
		if err := ctx.BindJSON(&ir); err != nil {
			ctx.JSON(http.StatusBadRequest, response.Error(
				"wrong types or values in json",
			))
			return
		}

		i := item.Item{
			Name:        ir.Name,
			Price:       ir.Price,
			Description: ir.Description,
		}

		userId, err := userID(ctx)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, response.Error(
				"wrong token",
			))
			return
		}

		fmt.Println(userId)

		id, err := srv.CreateItem(userId, i)
		if err != nil {
			serviceErr(ctx, err, op)
			return
		}

		ctx.JSON(http.StatusOK, response.OK(id))
	}
}

func Item(srv itemService) ginext.HandlerFunc {
	return func(ctx *ginext.Context) {
		const op = "internal.web.handlers.Item"

		idStr := ctx.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, response.Error(
				"wrong id value",
			))
			return
		}

		i, err := srv.Item(id)
		if err != nil {
			serviceErr(ctx, err, op)
			return
		}

		ctx.JSON(http.StatusOK, response.OK(i))
	}
}

func Items(srv itemService) ginext.HandlerFunc {
	return func(ctx *ginext.Context) {
		const op = "internal.web.handlers.Items"

		pageStr := ctx.Query("page")
		page, _ := strconv.Atoi(pageStr)

		items, err := srv.Items(page)
		if err != nil {
			serviceErr(ctx, err, op)
			return
		}

		ctx.JSON(http.StatusOK, response.OK(items))
	}
}

func UpdateItem(srv itemService) ginext.HandlerFunc {
	return func(ctx *ginext.Context) {
		const op = "internal.web.handlers.UpdateItem"

		idStr := ctx.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, response.Error(
				"wrong id value",
			))
			return
		}

		var ir item.ItemRequest
		if err := ctx.BindJSON(&ir); err != nil {
			ctx.JSON(http.StatusBadRequest, response.Error(
				"wrong types or values in json",
			))
			return
		}

		i := item.Item{
			ID:          id,
			Name:        ir.Name,
			Price:       ir.Price,
			Description: ir.Description,
		}

		userId, err := userID(ctx)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, response.Error(
				"wrong token",
			))
			return
		}

		err = srv.UpdateItem(userId, i)
		if err != nil {
			serviceErr(ctx, err, op)
			return
		}

		ctx.JSON(http.StatusOK, response.OK(id))
	}
}

func DeleteItem(srv itemService) ginext.HandlerFunc {
	return func(ctx *ginext.Context) {
		const op = "internal.web.handlers.DeleteItem"

		idStr := ctx.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, response.Error(
				"wrong id value",
			))
			return
		}

		userId, err := userID(ctx)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, response.Error(
				"wrong token",
			))
			return
		}

		err = srv.DeleteItem(userId, id)
		if err != nil {
			serviceErr(ctx, err, op)
			return
		}

		ctx.JSON(http.StatusOK, response.OK("ok"))
	}
}

func History(srv itemService) ginext.HandlerFunc {
	return func(ctx *ginext.Context) {
		const op = "internal.web.handlers.history"

		itemIdStr := ctx.Param("id")
		itemId, err := strconv.ParseUint(itemIdStr, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, response.Error(
				"wrong item id",
			))
			return
		}

		var opts item.Opts
		if err := ctx.BindQuery(&opts); err != nil {
			ctx.JSON(http.StatusBadRequest, response.Error(
				"wrong query args",
			))
			return
		}

		history, err := srv.History(opts, itemId)
		if err != nil {
			serviceErr(ctx, err, op)
			return
		}

		ctx.JSON(http.StatusOK, response.OK(history))
	}
}

func HistoryExport(srv itemService) ginext.HandlerFunc {
	return func(ctx *ginext.Context) {
		const op = "internal.web.handlers.HistoryExport"

		itemIdStr := ctx.Param("id")
		itemId, err := strconv.ParseUint(itemIdStr, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, response.Error(
				"wrong item id",
			))
			return
		}

		var opts item.Opts
		if err := ctx.BindQuery(&opts); err != nil {
			ctx.JSON(http.StatusBadRequest, response.Error(
				"wrong query args",
			))
			return
		}

		history, err := srv.History(opts, itemId)
		if err != nil {
			serviceErr(ctx, err, op)
			return
		}

		ctx.Header("Content-Type", "text/csv")
		ctx.Header(
			"Content-Disposition", fmt.Sprintf(
				`attachment; filename="history_%d.csv"`, itemId,
			),
		)

		srv.WriteHistory(ctx.Writer, history)
	}
}
