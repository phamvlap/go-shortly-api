package response

import (
	"time"

	"github.com/phamvlap/shortly-api/internal/domain/user"
)

type UserResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

func ToUserResponse(entity *user.User) UserResponse {
	return UserResponse{
		ID:        entity.ID.String(),
		Email:     entity.Email,
		Username:  entity.Username,
		CreatedAt: entity.CreatedAt,
	}
}
