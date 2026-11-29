package controllers

import (
	"errors"
	"strconv"

	"gov-asset-pool/services"
	"gov-asset-pool/utils"

	"github.com/gin-gonic/gin"
)

// GetNoticeList 本人消息列表（支持 is_read 与 category 过滤）
func GetNoticeList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))

	var isRead *bool
	if raw := c.Query("is_read"); raw != "" {
		switch raw {
		case "true", "1":
			v := true
			isRead = &v
		case "false", "0":
			v := false
			isRead = &v
		default:
			utils.Fail(c, 400, "参数错误: is_read 必须为 true/false")
			return
		}
	}

	category := c.Query("category")
	if category != "" {
		switch category {
		case services.NoticeCategoryTodo, services.NoticeCategoryResult, services.NoticeCategorySign:
		default:
			utils.Fail(c, 400, "参数错误: category 必须为 todo/result/sign")
			return
		}
	}

	list, total, err := services.GetNoticeList(c.GetUint("userID"), page, pageSize, isRead, category)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetNoticeUnreadCount 本人未读数（?scope=pending 只统计 todo+sign，供工作台角标）
func GetNoticeUnreadCount(c *gin.Context) {
	scope := c.Query("scope")
	if scope != "" && scope != services.NoticeScopePending {
		utils.Fail(c, 400, "参数错误: scope 仅支持 pending")
		return
	}
	count, err := services.GetNoticeUnreadCount(c.GetUint("userID"), scope)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, gin.H{"unread_count": count})
}

// MarkNoticeRead 单条已读（非本人返回 404）
func MarkNoticeRead(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的消息ID")
		return
	}

	if err := services.MarkNoticeRead(c.GetUint("userID"), uint(id)); err != nil {
		if errors.Is(err, services.ErrNoticeNotFound) {
			utils.Fail(c, 404, err.Error())
			return
		}
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, nil)
}

// MarkAllNoticesRead 本人全部已读
func MarkAllNoticesRead(c *gin.Context) {
	if err := services.MarkAllNoticesRead(c.GetUint("userID")); err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, nil)
}
