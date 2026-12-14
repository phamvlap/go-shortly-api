package response

import (
	"time"

	"github.com/phamvlap/shortly-api/internal/domain/user"
)

type GetStartedResponse struct {
	ID              *string    `json:"id"`
	Email           string     `json:"email"`
	IsSuperUser     bool       `json:"is_superuser"`
	Status          *string    `json:"status"`
	EmailVerified   bool       `json:"email_verified"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
}

func ToGetStartedResponse(email string, entity *user.User) GetStartedResponse {
	if entity == nil {
		return GetStartedResponse{
			ID:              nil,
			Email:           email,
			IsSuperUser:     false,
			Status:          nil,
			EmailVerifiedAt: nil,
		}
	}

	userID := entity.ID.String()
	status := string(entity.Status)
	return GetStartedResponse{
		ID:              &userID,
		Email:           email,
		IsSuperUser:     entity.IsSuperUser,
		Status:          &status,
		EmailVerified:   entity.IsEmailVerified(),
		EmailVerifiedAt: entity.EmailVerifiedAt,
	}
}
