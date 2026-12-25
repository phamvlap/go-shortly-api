package queue

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/hibiken/asynq"
	"github.com/phamvlap/shortly-api/internal/application/ports"
)

func TestProducer_EnqueueRegisterVerificationEmailTask(t *testing.T) {
	t.Run("enqueues task with expected type, payload, queue, and options", func(t *testing.T) {
		mr := miniredis.RunT(t)
		opt := asynq.RedisClientOpt{Addr: mr.Addr()}

		client := asynq.NewClient(opt)
		defer client.Close()
		inspector := asynq.NewInspector(opt)
		defer inspector.Close()

		producer := NewProducer(client)
		err := producer.EnqueueRegisterVerificationEmailTask(context.Background(), ports.RegisterVerificationEmailPayload{
			Email: "alice@example.com",
			Token: "123456",
		})
		if err != nil {
			t.Fatalf("EnqueueRegisterVerificationEmailTask failed: %v", err)
		}

		tasks, err := inspector.ListPendingTasks(QueueDefault)
		if err != nil {
			t.Fatalf("ListPendingTasks failed: %v", err)
		}
		if len(tasks) != 1 {
			t.Fatalf("expected 1 pending task, got %d", len(tasks))
		}

		task := tasks[0]
		if task.Type != TypeSendRegisterVerificationEmail {
			t.Fatalf("type=%q, want %q", task.Type, TypeSendRegisterVerificationEmail)
		}
		if task.Queue != QueueDefault || task.MaxRetry != 5 || task.Timeout != 60*time.Second || task.Retention != 24*time.Hour {
			t.Fatalf("unexpected task options: queue=%q maxRetry=%d timeout=%v retention=%v", task.Queue, task.MaxRetry, task.Timeout, task.Retention)
		}

		var decoded ports.RegisterVerificationEmailPayload
		if err := json.Unmarshal(task.Payload, &decoded); err != nil {
			t.Fatalf("unmarshal payload failed: %v", err)
		}
		if decoded.Email != "alice@example.com" || decoded.Token != "123456" {
			t.Fatalf("unexpected payload: %+v", decoded)
		}
	})

	t.Run("returns error when redis is unavailable", func(t *testing.T) {
		mr := miniredis.RunT(t)
		addr := mr.Addr()
		mr.Close()

		client := asynq.NewClient(asynq.RedisClientOpt{Addr: addr})
		defer client.Close()

		producer := NewProducer(client)
		err := producer.EnqueueRegisterVerificationEmailTask(context.Background(), ports.RegisterVerificationEmailPayload{
			Email: "alice@example.com",
			Token: "123456",
		})
		if err == nil {
			t.Fatal("expected error when redis is closed")
		}
	})
}

func TestProducer_EnqueuePasswordResetEmailTask(t *testing.T) {
	mr := miniredis.RunT(t)
	opt := asynq.RedisClientOpt{Addr: mr.Addr()}

	client := asynq.NewClient(opt)
	defer client.Close()
	inspector := asynq.NewInspector(opt)
	defer inspector.Close()

	producer := NewProducer(client)
	err := producer.EnqueuePasswordResetEmailTask(context.Background(), ports.PasswordResetEmailPayload{
		Email: "bob@example.com",
		Token: "654321",
	})
	if err != nil {
		t.Fatalf("EnqueuePasswordResetEmailTask failed: %v", err)
	}

	tasks, err := inspector.ListPendingTasks(QueueDefault)
	if err != nil {
		t.Fatalf("ListPendingTasks failed: %v", err)
	}
	if len(tasks) != 1 || tasks[0].Type != TypeSendPasswordResetEmail {
		t.Fatalf("unexpected pending tasks: %+v", tasks)
	}

	var decoded ports.PasswordResetEmailPayload
	if err := json.Unmarshal(tasks[0].Payload, &decoded); err != nil {
		t.Fatalf("unmarshal payload failed: %v", err)
	}
	if decoded.Email != "bob@example.com" || decoded.Token != "654321" {
		t.Fatalf("unexpected payload: %+v", decoded)
	}
}
