package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const gatewayUpdatePath = "api/internal/update"

type GatewayService struct {
	ServiceName string
	client      *http.Client
}

type UpdateRoomRequest struct {
	UserID string `json:"user_id"`
	RoomID string `json:"room_id"`
}

func NewGatewayService(serviceName string) *GatewayService {
	return &GatewayService{
		ServiceName: serviceName,
		client: &http.Client{
			Transport: http.DefaultTransport.(*http.Transport).Clone(),
			Timeout:   5 * time.Second,
		},
	}
}

// CloseIdleConnections releases idle HTTP connections after requests have completed.
func (s *GatewayService) CloseIdleConnections() {
	s.client.CloseIdleConnections()
}

func (s *GatewayService) RequestGatewayRoomUpdate(
	ctx context.Context,
	gatewayURL string,
	userID string,
	roomID string,
) error {
	endpoint, err := url.JoinPath(gatewayURL, gatewayUpdatePath)
	if err != nil {
		return fmt.Errorf("create gateway update URL: %w", err)
	}

	payload := UpdateRoomRequest{
		UserID: userID,
		RoomID: roomID,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal gateway update request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		bytes.NewReader(body),
	)

	if err != nil {
		return fmt.Errorf("create gateway update request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("request gateway [%s] failed: %w", gatewayURL, err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf(
			"request gateway [%s] failed: status %d",
			gatewayURL,
			resp.StatusCode,
		)
	}

	return nil
}
