package main

import (
	"flag"
	"fmt"

	"github.com/ohno104dev/livechat-api/internal/config"
	"github.com/ohno104dev/livechat-api/internal/redis"
)

func main() {
	mode := flag.String("mode", "dev", "run mode")
	flag.Parse()

	cfg, err := config.NewConfig(mode)
	if err != nil {
		panic(err)
	}

	fmt.Println(cfg)

	redisService := redis.NewRedisService(&cfg.Redis)
	defer redisService.Close()
}
