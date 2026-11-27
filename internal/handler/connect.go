package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"unicode"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/ohno104dev/livechat-api/internal/consul"
	"github.com/ohno104dev/livechat-api/internal/gateway"
	"github.com/ohno104dev/livechat-api/internal/httperror"
	"github.com/ohno104dev/livechat-api/internal/redis"
	"github.com/ohno104dev/livechat-api/internal/token"
)

const (
	maxUsernameCharacters = 36
)

type ConnectHandler struct {
	redisService   *redis.RedisService
	consulService  *consul.ConsulService
	gatewayService *gateway.GatewayService
	tokenService   *token.TokenService
}

func NewConnectHandler(redisService *redis.RedisService, consulService *consul.ConsulService, gatewayService *gateway.GatewayService, tokenService *token.TokenService) *ConnectHandler {
	return &ConnectHandler{
		redisService:   redisService,
		consulService:  consulService,
		gatewayService: gatewayService,
		tokenService:   tokenService,
	}
}

type ConnectRequest struct {
	Username string `json:"username" binding:"required"`
}

type ConnectResponse struct {
	IsConnected bool    `json:"is_connected"`
	WSToken     *string `json:"ws_token"`
}

func (h *ConnectHandler) Connect(c *gin.Context) {
	var req ConnectRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		slog.Warn("invalid connect request", "error", err)

		httperror.BadRequest(c)
		return
	}

	if err := validUsername(req.Username); err != nil {
		slog.Warn("invalid username", "error", err)

		httperror.UsernameValidationFailed(c, err.Error())
		return
	}

	ctx := c.Request.Context()

	taken, err := h.redisService.IsUsernameTaken(ctx, req.Username)
	if err != nil {
		slog.Error("check username availability failed",
			"username", req.Username,
			"error", err,
		)

		httperror.InternalServerError(c)
		return
	}

	if taken {
		slog.Info("username is already taken", "username", req.Username)
		httperror.UsernameTaken(c)

		return
	}

	// record, err := h.redisService.GetConnectionRecord(
	// 	ctx,
	// 	req.UserID,
	// )

	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{
	// 		"Error": err.Error(),
	// 	})
	// 	return
	// }

	// var gatewayURL string
	// if record != nil {
	// 	gatewayURL, err = h.consulService.GetServiceURL(
	// 		ctx,
	// 		record.Node,
	// 		h.gatewayService.ServiceName,
	// 		record.ServiceID,
	// 	)
	// 	if err != nil {
	// 		c.JSON(http.StatusInternalServerError, ErrorResponse{
	// 			Error: err.Error(),
	// 		})
	// 		return
	// 	}
	// }

	// if gatewayURL == "" {
	// 	wsToken, err := h.tokenService.GenerateWSToken(
	// 		&token.TokenData{
	// 			UserID:   req.UserID,
	// 			UserName: req.UserName,
	// 		},
	// 	)

	// 	if err != nil {
	// 		c.JSON(http.StatusInternalServerError, ErrorResponse{
	// 			Error: err.Error(),
	// 		})
	// 		return
	// 	}

	// 	c.JSON(http.StatusOK, ConnectResponse{
	// 		IsConnected: false,
	// 		WSToken:     &wsToken,
	// 	})
	// 	return
	// }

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

	c.JSON(http.StatusOK, ConnectResponse{IsConnected: true})
}

func validUsername(name string) error {
	if !utf8.ValidString(name) {
		return errors.New("username must be valid UTF-8")
	}

	if name == "" {
		return errors.New("username is required")
	}

	count := 0
	for _, r := range name {
		switch {
		case unicode.Is(unicode.Han, r):
		case r >= 'A' && r <= 'Z':
		case r >= 'a' && r <= 'z':
		case r >= '0' && r <= '9':
		default:
			return errors.New("username allows only Chinese, English letters, and 0-9")
		}

		count++
		if count > maxUsernameCharacters {
			return fmt.Errorf("username must not exceed %d characters", maxUsernameCharacters)
		}
	}

	return nil
}
