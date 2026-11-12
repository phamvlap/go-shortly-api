package response

import (
	"time"

	"github.com/phamvlap/shortly-api/internal/domain/user"
)

type GetStartedResponse struct {
	ID              *string    `json:"id"`
	Email           string     `json:"email"`
	IsSuperUser     bool       `json:"is_superuser"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
}

func ToGetStartedResponse(email string, entity *user.User) GetStartedResponse {
	if entity == nil {
		return GetStartedResponse{
			ID:              nil,
			Email:           email,
			IsSuperUser:     false,
			EmailVerifiedAt: nil,
		}
	}

	userId := entity.ID.String()
	return GetStartedResponse{
		ID:              &userId,
		Email:           email,
		IsSuperUser:     entity.IsSuperUser,
		EmailVerifiedAt: entity.EmailVerifiedAt,
	}
}
