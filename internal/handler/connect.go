package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ohno104dev/livechat-api/internal/consul"
	"github.com/ohno104dev/livechat-api/internal/gateway"
	"github.com/ohno104dev/livechat-api/internal/redis"
	"github.com/ohno104dev/livechat-api/internal/token"
)

type ConnectHandler struct {
	redisService   *redis.RedisService
	consulService  *consul.ConsulService
	gatewayService *gateway.GatewayService
	tokenService   *token.TokenService
}

type ConnectRequest struct {
	UserID   string `json:"user_id" binding:"required"`
	UserName string `json:"user_name" binding:"required"`
}

type ConnectResponse struct {
	IsConnected bool    `json:"is_connected"`
	WSToken     *string `json:"ws_token"`
}

// type ErrorResponse struct {
// 	Error string `json:"error"`
// }

func (h *ConnectHandler) Connect(c *gin.Context) {
	var req ConnectRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: err.Error(),
		})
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

	var gatewayURL string
	if record != nil {
		gatewayURL, err = h.consulService.GetServiceURL(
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
	}

	if gatewayURL == "" {
		wsToken, err := h.tokenService.GenerateWSToken(
			&token.TokenData{
				UserID:   req.UserID,
				UserName: req.UserName,
			},
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Error: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, ConnectResponse{
			IsConnected: false,
			WSToken:     &wsToken,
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
		if err := h.gatewayService.RequestGatewayRoomUpdate(
			ctx,
			gatewayURL,
			req.UserID,
			defaultRoomID,
		); err != nil {
			c.JSON(http.StatusBadGateway, ErrorResponse{
				Error: err.Error(),
			})
			return
		}
	}
}
