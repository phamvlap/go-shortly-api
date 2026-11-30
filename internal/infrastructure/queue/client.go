package queue

import (
	"crypto/tls"
	"net"

	"github.com/hibiken/asynq"
)

// NewRedisClientOpt builds Asynq Redis connection options, enabling TLS when tlsEnabled is true.
func NewRedisClientOpt(redisAddr string, username string, password string, db int, tlsEnabled bool) asynq.RedisClientOpt {
	opt := asynq.RedisClientOpt{
		Addr:     redisAddr,
		Username: username,
		Password: password,
		DB:       db,
	}

	if tlsEnabled {
		host, _, err := net.SplitHostPort(redisAddr)
		if err != nil {
			host = redisAddr
		}
		opt.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: host,
		}
	}

	return opt
}

// NewClient creates an Asynq client configured with the provided Redis connection settings.
func NewClient(redisAddr string, username string, password string, db int, tlsEnabled bool) *asynq.Client {
	return asynq.NewClient(NewRedisClientOpt(redisAddr, username, password, db, tlsEnabled))
}
