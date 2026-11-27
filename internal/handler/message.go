package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ohno104dev/livechat-api/internal/consul"
	"github.com/ohno104dev/livechat-api/internal/gateway"
	"github.com/ohno104dev/livechat-api/internal/redis"
)

type MessageHandler struct {
	redisService   *redis.RedisService
	consulService  *consul.ConsulService
	gatewayService *gateway.GatewayService
}

func NewMessageHandler(redisService *redis.RedisService, consulService *consul.ConsulService, gatewayService *gateway.GatewayService) *MessageHandler {
	return &MessageHandler{
		redisService:   redisService,
		consulService:  consulService,
		gatewayService: gatewayService,
	}
}

type MessageRequest struct {
	UserID   string `json:"user_id" binding:"required"`
	UserName string `json:"user_name" binding:"required"`
	Content  string `json:"content"`
}

func (h *MessageHandler) Message(c *gin.Context) {
	var req MessageRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	if strings.TrimSpace(req.Content) == "" {
		c.Status(http.StatusOK)
		return
	}

	ctx := c.Request.Context()

	record, err := h.redisService.GetConnectionRecord(
		ctx,
		req.UserID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	if record == nil {
		c.JSON(http.StatusConflict, ErrorResponse{Error: "未建立連線"})
		return
	}

	gatewayURL, err := h.consulService.GetServiceURL(
		ctx,
		record.Node,
		h.gatewayService.ServiceName,
		record.ServiceID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	if gatewayURL == "" {
		c.JSON(http.StatusConflict, ErrorResponse{
			Error: "未建立連線",
		})
		return
	}

	inRoom, err := h.redisService.IsConnectionInRoom(
		ctx,
		req.UserID,
		defaultRoomID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	if !inRoom {
		c.JSON(http.StatusForbidden, ErrorResponse{
			Error: "未加入Room",
		})
		return
	}

	message := redis.MessagePayload{
		UserID:   req.UserID,
		UserName: req.UserName,
		RoomID:   defaultRoomID,
		Content:  req.Content,
		Timestamp: uint64(
			time.Now().UnixMilli(),
		),
	}

	if err := h.redisService.PublishMessage(ctx, &message); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	c.Status(http.StatusOK)
}
