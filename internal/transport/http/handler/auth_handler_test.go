package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/auth"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/refreshtoken"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

type stubTxManager struct{}

func (stubTxManager) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type stubUserRepo struct {
	users     map[string]*user.User
	byID      map[uuid.UUID]*user.User
	exists    bool
	createErr error
	findErr   error
}

func (r *stubUserRepo) Create(_ context.Context, u *user.User) error {
	if r.createErr != nil {
		return r.createErr
	}
	if r.users == nil {
		r.users = map[string]*user.User{}
	}
	r.users[u.Email] = u
	return nil
}
func (r *stubUserRepo) ExistsByEmail(context.Context, string) (bool, error) {
	return r.exists, nil
}
func (r *stubUserRepo) FindByID(_ context.Context, id uuid.UUID) (*user.User, error) {
	if u, ok := r.byID[id]; ok {
		return u, nil
	}
	return nil, user.ErrNotFound
}
func (r *stubUserRepo) FindByEmail(_ context.Context, email string) (*user.User, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	u, ok := r.users[email]
	if !ok {
		return nil, user.ErrNotFound
	}
	return u, nil
}
func (r *stubUserRepo) FindByEmailForUpdate(ctx context.Context, email string) (*user.User, error) {
	return r.FindByEmail(ctx, email)
}
func (r *stubUserRepo) MarkEmailAsVerified(context.Context, uuid.UUID, time.Time) error {
	return nil
}
func (r *stubUserRepo) UpdatePasswordHash(context.Context, uuid.UUID, string) error {
	return nil
}

type stubCodeRepo struct {
	code   *verificationcode.VerificationCode
	byHash *verificationcode.VerificationCode
}

func (r *stubCodeRepo) Save(_ context.Context, c *verificationcode.VerificationCode) error {
	r.code = c
	if c.Purpose == verificationcode.PurposePasswordResetToken {
		r.byHash = c
	}
	return nil
}
func (r *stubCodeRepo) FindLatestByUserIDForUpdate(context.Context, uuid.UUID, verificationcode.Purpose) (*verificationcode.VerificationCode, error) {
	if r.code == nil {
		return nil, verificationcode.ErrNotFound
	}
	return r.code, nil
}
func (r *stubCodeRepo) FindByCodeHashForUpdate(context.Context, string, verificationcode.Purpose) (*verificationcode.VerificationCode, error) {
	if r.byHash == nil {
		return nil, verificationcode.ErrNotFound
	}
	return r.byHash, nil
}
func (r *stubCodeRepo) MarkAsUsed(context.Context, uuid.UUID, time.Time) error { return nil }
func (r *stubCodeRepo) InvalidatePreviousActiveCodes(context.Context, uuid.UUID, verificationcode.Purpose) error {
	return nil
}

type stubHasher struct{ compareErr error }

func (h stubHasher) Hash(pw string) (string, error) { return "hash:" + pw, nil }
func (h stubHasher) Compare(string, string) error   { return h.compareErr }

type stubProducer struct{ err error }

func (p stubProducer) EnqueueRegisterVerificationEmailTask(context.Context, ports.RegisterVerificationEmailPayload) error {
	return p.err
}
func (p stubProducer) EnqueuePasswordResetEmailTask(context.Context, ports.PasswordResetEmailPayload) error {
	return p.err
}

type stubJWT struct{}

func (stubJWT) Issue(uuid.UUID) (*ports.AccessToken, error) {
	now := time.Now().UTC()
	return &ports.AccessToken{Token: "jwt-tok", ExpiresIn: 900, IssuedAt: now.Unix(), ExpiresAt: now.Add(15 * time.Minute).Unix()}, nil
}
func (stubJWT) Verify(string) (*ports.Principal, error) { return nil, nil }

type stubOpaque struct{}

func (stubOpaque) Generate() (string, []byte, error) { return "raw-rt", []byte("hash-rt"), nil }
func (stubOpaque) Hash(raw string) []byte            { return []byte("hash:" + raw) }

type stubRTRepo struct {
	tok     *refreshtoken.RefreshToken
	findErr error
}

func (r *stubRTRepo) Create(context.Context, *refreshtoken.RefreshToken) error { return nil }
func (r *stubRTRepo) FindByTokenHashForUpdate(context.Context, []byte) (*refreshtoken.RefreshToken, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	if r.tok == nil {
		return nil, refreshtoken.ErrNotFound
	}
	return r.tok, nil
}
func (r *stubRTRepo) Revoke(context.Context, uuid.UUID, time.Time) error            { return nil }
func (r *stubRTRepo) RevokeByFamilyID(context.Context, uuid.UUID, time.Time) error  { return nil }
func (r *stubRTRepo) RevokeAllByUserID(context.Context, uuid.UUID, time.Time) error { return nil }

func TestAuthHandler_NullBodyDoesNotPanic(t *testing.T) {
	repo := &stubUserRepo{users: map[string]*user.User{}}
	authHandler := NewAuthHandler(
		auth.NewGetStartedUseCase(repo),
		nil, nil, nil, nil, nil,
		auth.NewLogoutUseCase(nil, nil, nil),
		nil, nil, nil,
	)

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Post("/get-started", authHandler.GetStarted)
	app.Post("/logout", authHandler.Logout)

	t.Run("get-started with JSON null returns 400 validation error", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/get-started", strings.NewReader("null"))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", resp.StatusCode)
		}
	})

	t.Run("logout with JSON null returns 204", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader("null"))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("expected status 204, got %d", resp.StatusCode)
		}
	})
}

func TestAuthHandler_GetStartedReturnsNormalizedEmail(t *testing.T) {
	existingUser, err := user.NewUser("alice@example.com", "alice123", "hash")
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	repo := &stubUserRepo{users: map[string]*user.User{"alice@example.com": existingUser}}
	authHandler := NewAuthHandler(auth.NewGetStartedUseCase(repo), nil, nil, nil, nil, nil, nil, nil, nil, nil)

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Post("/get-started", authHandler.GetStarted)

	tests := []struct {
		name      string
		rawEmail  string
		wantEmail string
		wantFound bool
	}{
		{name: "existing user with mixed-case and whitespace email", rawEmail: "  ALICE@Example.COM  ", wantEmail: "alice@example.com", wantFound: true},
		{name: "non-existent user with mixed-case and whitespace email", rawEmail: "  BOB@Example.COM  ", wantEmail: "bob@example.com", wantFound: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/get-started", strings.NewReader(`{"email":"`+tc.rawEmail+`"}`))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("expected status 200, got %d", resp.StatusCode)
			}

			var body response.GetStartedResponse
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}
			if body.Email != tc.wantEmail {
				t.Fatalf("expected normalized email %q, got %q", tc.wantEmail, body.Email)
			}
			if tc.wantFound && body.ID == nil {
				t.Fatal("expected non-nil user ID for existing user")
			}
			if !tc.wantFound && body.ID != nil {
				t.Fatalf("expected nil user ID for non-existent user, got %v", *body.ID)
			}
		})
	}
}

func TestAuthHandler_AllEndpoints(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	now := time.Now().UTC()

	verifiedUser, _ := user.NewUser("verified@example.com", "ver12345", "hash:password123")
	verifiedUser.EmailVerifiedAt = &now
	unverifiedUser, _ := user.NewUser("unverified@example.com", "unv12345", "hash:password123")
	vc, plainCode, _ := verificationcode.NewVerificationCode(secret, unverifiedUser.ID, verificationcode.PurposeEmailVerification, 15*time.Minute)
	activeRT := &refreshtoken.RefreshToken{ID: uuid.New(), UserID: verifiedUser.ID, FamilyID: uuid.New(), ExpiresAt: now.Add(time.Hour)}

	userRepo := &stubUserRepo{
		users: map[string]*user.User{
			verifiedUser.Email:   verifiedUser,
			unverifiedUser.Email: unverifiedUser,
		},
		byID: map[uuid.UUID]*user.User{
			verifiedUser.ID:   verifiedUser,
			unverifiedUser.ID: unverifiedUser,
		},
	}
	codeRepo := &stubCodeRepo{code: vc}
	rtRepo := &stubRTRepo{tok: activeRT}
	loginUC, _ := auth.NewLoginUseCase(userRepo, stubHasher{}, rtRepo, stubJWT{}, stubOpaque{}, time.Hour)

	h := NewAuthHandler(
		auth.NewGetStartedUseCase(userRepo),
		auth.NewRegisterUseCase(stubTxManager{}, userRepo, codeRepo, stubHasher{}, stubProducer{}, secret),
		auth.NewVerifyEmailUseCase(stubTxManager{}, userRepo, codeRepo, secret),
		auth.NewResendVerificationUseCase(stubTxManager{}, userRepo, codeRepo, stubProducer{}, secret),
		loginUC,
		auth.NewRefreshUseCase(stubTxManager{}, rtRepo, userRepo, stubJWT{}, stubOpaque{}, time.Hour),
		auth.NewLogoutUseCase(stubTxManager{}, rtRepo, stubOpaque{}),
		auth.NewForgotPasswordUseCase(stubTxManager{}, userRepo, codeRepo, stubProducer{}, secret),
		auth.NewVerifyResetCodeUseCase(stubTxManager{}, userRepo, codeRepo, stubOpaque{}, secret),
		auth.NewResetPasswordUseCase(stubTxManager{}, userRepo, codeRepo, rtRepo, stubHasher{}, stubOpaque{}),
	)

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Post("/register", h.Register)
	app.Post("/verify-email", h.VerifyEmail)
	app.Post("/resend-verification", h.ResendVerificationEmail)
	app.Post("/login", h.Login)
	app.Post("/refresh", h.Refresh)
	app.Post("/logout", h.Logout)
	app.Post("/forgot-password", h.ForgotPassword)
	app.Post("/verify-reset-code", h.VerifyResetCode)
	app.Post("/reset-password", h.ResetPassword)

	postJSON := func(path, body string) *http.Response {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("POST %s failed: %v", path, err)
		}
		return resp
	}

	t.Run("Register 201 and 409 conflict", func(t *testing.T) {
		resp := postJSON("/register", `{"email":"new@example.com","password":"password123"}`)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d", resp.StatusCode)
		}
		var uResp response.UserResponse
		if err := json.NewDecoder(resp.Body).Decode(&uResp); err != nil || uResp.Email != "new@example.com" {
			t.Fatalf("unexpected register response: %+v (err=%v)", uResp, err)
		}

		userRepo.exists = true
		defer func() { userRepo.exists = false }()
		respDup := postJSON("/register", `{"email":"new@example.com","password":"password123"}`)
		defer respDup.Body.Close()
		if respDup.StatusCode != http.StatusConflict {
			t.Fatalf("expected 409, got %d", respDup.StatusCode)
		}
	})

	t.Run("VerifyEmail 200 and 400 invalid code", func(t *testing.T) {
		codeRepo.code = vc
		resp := postJSON("/verify-email", `{"email":"unverified@example.com","token":"`+plainCode+`"}`)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}

		wrong := "000000"
		if plainCode == wrong {
			wrong = "111111"
		}
		respBad := postJSON("/verify-email", `{"email":"unverified@example.com","token":"`+wrong+`"}`)
		defer respBad.Body.Close()
		if respBad.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", respBad.StatusCode)
		}
	})

	t.Run("ResendVerificationEmail 200 and 400 validation", func(t *testing.T) {
		resp := postJSON("/resend-verification", `{"email":"unverified@example.com"}`)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		respBad := postJSON("/resend-verification", `{"email":"not-email"}`)
		defer respBad.Body.Close()
		if respBad.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", respBad.StatusCode)
		}
	})

	t.Run("Login 200 and 403 unverified", func(t *testing.T) {
		resp := postJSON("/login", `{"email":"verified@example.com","password":"password123"}`)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		var lResp response.LoginResponse
		if err := json.NewDecoder(resp.Body).Decode(&lResp); err != nil || lResp.AccessToken != "jwt-tok" || lResp.RefreshToken != "raw-rt" {
			t.Fatalf("unexpected login response: %+v (err=%v)", lResp, err)
		}

		respUnv := postJSON("/login", `{"email":"unverified@example.com","password":"password123"}`)
		defer respUnv.Body.Close()
		if respUnv.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", respUnv.StatusCode)
		}
	})

	t.Run("Refresh 200 and 401 unknown token", func(t *testing.T) {
		resp := postJSON("/refresh", `{"refresh_token":"some-token"}`)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		var rResp response.RefreshResponse
		if err := json.NewDecoder(resp.Body).Decode(&rResp); err != nil || rResp.AccessToken != "jwt-tok" || rResp.RefreshToken != "raw-rt" {
			t.Fatalf("unexpected refresh response: %+v (err=%v)", rResp, err)
		}

		rtRepo.tok = nil
		defer func() { rtRepo.tok = activeRT }()
		respUnauth := postJSON("/refresh", `{"refresh_token":"missing"}`)
		defer respUnauth.Body.Close()
		if respUnauth.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", respUnauth.StatusCode)
		}
	})

	t.Run("Logout empty body without Content-Type returns 204, valid body returns 204, malformed JSON returns 400, repo error returns 500", func(t *testing.T) {
		reqEmpty := httptest.NewRequest(http.MethodPost, "/logout", nil)
		respEmpty, _ := app.Test(reqEmpty)
		respEmpty.Body.Close()
		if respEmpty.StatusCode != http.StatusNoContent {
			t.Fatalf("expected 204 on empty body, got %d", respEmpty.StatusCode)
		}

		respValid := postJSON("/logout", `{"refresh_token":"tok"}`)
		respValid.Body.Close()
		if respValid.StatusCode != http.StatusNoContent {
			t.Fatalf("expected 204 on valid body, got %d", respValid.StatusCode)
		}

		respBad := postJSON("/logout", `{invalid`)
		respBad.Body.Close()
		if respBad.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 on malformed JSON bind error, got %d", respBad.StatusCode)
		}

		rtRepo.findErr = errors.New("db down")
		defer func() { rtRepo.findErr = nil }()
		respErr := postJSON("/logout", `{"refresh_token":"tok"}`)
		respErr.Body.Close()
		if respErr.StatusCode != http.StatusInternalServerError {
			t.Fatalf("expected 500 on repo error, got %d", respErr.StatusCode)
		}
	})

	t.Run("Password reset flow: forgot-password 202, verify-reset-code 200, reset-password 200", func(t *testing.T) {
		respForgot := postJSON("/forgot-password", `{"email":"verified@example.com"}`)
		defer respForgot.Body.Close()
		if respForgot.StatusCode != http.StatusAccepted {
			t.Fatalf("expected 202 on forgot-password, got %d", respForgot.StatusCode)
		}

		// Seed a known OTP for verified user and verify it.
		resetOTP, plainOTP, _ := verificationcode.NewVerificationCode(secret, verifiedUser.ID, verificationcode.PurposePasswordReset, 10*time.Minute)
		codeRepo.code = resetOTP

		respVerify := postJSON("/verify-reset-code", `{"email":"verified@example.com","token":"`+plainOTP+`"}`)
		defer respVerify.Body.Close()
		if respVerify.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 on verify-reset-code, got %d", respVerify.StatusCode)
		}
		var verifyBody response.VerifyResetCodeResponse
		if err := json.NewDecoder(respVerify.Body).Decode(&verifyBody); err != nil {
			t.Fatalf("decode verify-reset-code failed: %v", err)
		}
		if verifyBody.ResetToken == "" || verifyBody.ExpiresAt.IsZero() {
			t.Fatalf("unexpected verify-reset-code body: %+v", verifyBody)
		}

		respReset := postJSON("/reset-password", `{"reset_token":"`+verifyBody.ResetToken+`","new_password":"NewPassword123!"}`)
		defer respReset.Body.Close()
		if respReset.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 on reset-password, got %d", respReset.StatusCode)
		}

		respBadReset := postJSON("/reset-password", `{"reset_token":"`+verifyBody.ResetToken+`","new_password":"short"}`)
		respBadReset.Body.Close()
		if respBadReset.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 for short new_password, got %d", respBadReset.StatusCode)
		}
	})
}
