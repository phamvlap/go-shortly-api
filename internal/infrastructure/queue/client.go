package queue

import (
	"github.com/hibiken/asynq"
)

func NewClient(redisAddr string, username string, password string, db int) *asynq.Client {
	return asynq.NewClient(asynq.RedisClientOpt{
		Addr:     redisAddr,
		Username: username,
		Password: password,
		DB:       db,
	})
}
