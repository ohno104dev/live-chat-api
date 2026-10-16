package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/ohno104dev/livechat-api/internal/config"
	"github.com/redis/go-redis/v9"
)

const (
	// fixRoomID      = "lobby"
	messageChannel = "live-chat-channel"
	recentLimit    = 20
)

type ConnectionRecord struct {
	Node      string
	ServiceID string
}

type MessagePayload struct {
	UserID    string
	UserName  string
	RoomID    string
	Content   string
	Timestamp uint64
}

type RedisService struct {
	client *redis.ClusterClient
}

func NewRedisService(cfg *config.RedisConfig) *RedisService {
	client := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs:    cfg.Urls,
		Password: cfg.Password,
	})

	return &RedisService{
		client: client,
	}
}

func (s *RedisService) Close() error {
	return s.client.Close()
}

func (s *RedisService) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

func (s *RedisService) connectionGatewayKey(userID string) string {
	return fmt.Sprintf("gateway:%s", userID)
}

func (s *RedisService) connectionRoomsKey(userID string) string {
	return fmt.Sprintf("rooms:%s", userID)
}

func (s *RedisService) roomRecentMessageKey(roomID string) string {
	return fmt.Sprintf("room:%s:recent_messages", roomID)
}

func (s *RedisService) messageChannel() string {
	return messageChannel
}

func (s *RedisService) GetConnectionRecord(ctx context.Context, userID string) (*ConnectionRecord, error) {
	key := s.connectionGatewayKey(userID)

	value, err := s.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("get connection record error: %s", err)
	}

	node, serviceID, ok := strings.Cut(value, ":")
	if !ok || node == "" || serviceID == "" || strings.Contains(serviceID, ":") {
		return nil, errors.New("invalid connection record format")
	}

	return &ConnectionRecord{
		Node:      node,
		ServiceID: serviceID,
	}, nil
}

func (s *RedisService) IsConnectionInRoom(
	ctx context.Context,
	userID string,
	roomID string,
) (bool, error) {
	key := s.connectionRoomsKey(userID)

	exists, err := s.client.SIsMember(ctx, key, roomID).Result()
	if err != nil {
		return false, fmt.Errorf("check room membership error: %w", err)
	}

	return exists, nil
}

func (s *RedisService) PublishMessage(ctx context.Context, payload *MessagePayload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal message error: %w", err)
	}

	if err := s.updateRoomRecentMessage(ctx, payload.RoomID, &data); err != nil {
		return err
	}

	if err := s.client.Publish(ctx, s.messageChannel(), data).Err(); err != nil {
		return fmt.Errorf("publish message error: %w", err)
	}

	return nil
}

func (s *RedisService) updateRoomRecentMessage(
	ctx context.Context,
	roomID string,
	data *[]byte,
) error {
	key := s.roomRecentMessageKey(roomID)

	_, err := s.client.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.LPush(ctx, key, data)
		pipe.LTrim(ctx, key, 0, recentLimit-1)
		return nil
	})
	if err != nil {
		return fmt.Errorf("update recent messages error: %w", err)
	}

	return nil
}
