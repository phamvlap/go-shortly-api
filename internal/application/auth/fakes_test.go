package auth

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/refreshtoken"
	"github.com/phamvlap/shortly-api/internal/domain/user"
	"github.com/phamvlap/shortly-api/internal/domain/verificationcode"
)

type fakeTxManager struct {
	committed  int
	rolledBack int
}

func (m *fakeTxManager) WithinTransaction(ctx context.Context, fn func(txCtx context.Context) error) error {
	if err := fn(ctx); err != nil {
		m.rolledBack++
		return err
	}
	m.committed++
	return nil
}

type fakeUserRepo struct {
	user             *user.User
	existsByEmail    bool
	existsErr        error
	findByEmailErr   error
	findByIDErr      error
	createErr        error
	createFn         func(ctx context.Context, entity *user.User) error
	markVerifiedErr     error
	updatePasswordErr   error
	lastEmailQueried    string
	findForUpdateHit    bool
	createCalls         int
	markVerifiedHit     bool
	updatedPasswordHash string
}

func (r *fakeUserRepo) Create(ctx context.Context, entity *user.User) error {
	r.createCalls++
	if r.createFn != nil {
		return r.createFn(ctx, entity)
	}
	if r.createErr != nil {
		return r.createErr
	}
	r.user = entity
	return nil
}

func (r *fakeUserRepo) ExistsByEmail(_ context.Context, email string) (bool, error) {
	r.lastEmailQueried = email
	if r.existsErr != nil {
		return false, r.existsErr
	}
	return r.existsByEmail, nil
}

func (r *fakeUserRepo) FindByID(context.Context, uuid.UUID) (*user.User, error) {
	if r.findByIDErr != nil {
		return nil, r.findByIDErr
	}
	if r.user == nil {
		return nil, user.ErrNotFound
	}
	return r.user, nil
}

func (r *fakeUserRepo) FindByEmail(_ context.Context, email string) (*user.User, error) {
	r.lastEmailQueried = email
	if r.findByEmailErr != nil {
		return nil, r.findByEmailErr
	}
	if r.user == nil {
		return nil, user.ErrNotFound
	}
	return r.user, nil
}

func (r *fakeUserRepo) FindByEmailForUpdate(ctx context.Context, email string) (*user.User, error) {
	r.findForUpdateHit = true
	return r.FindByEmail(ctx, email)
}

func (r *fakeUserRepo) MarkEmailAsVerified(context.Context, uuid.UUID, time.Time) error {
	r.markVerifiedHit = true
	return r.markVerifiedErr
}

func (r *fakeUserRepo) UpdatePasswordHash(_ context.Context, _ uuid.UUID, passwordHash string) error {
	if r.updatePasswordErr != nil {
		return r.updatePasswordErr
	}
	r.updatedPasswordHash = passwordHash
	return nil
}

type fakeVerificationCodeRepo struct {
	saved            *verificationcode.VerificationCode
	byHash           *verificationcode.VerificationCode
	saveErr          error
	findLatestErr    error
	findByHashErr    error
	markAsUsedErr    error
	invalidateErr    error
	invalidated      bool
	markAsUsedCalled bool
	findLatestCalled bool
	findByHashCalled bool
}

func (r *fakeVerificationCodeRepo) Save(_ context.Context, entity *verificationcode.VerificationCode) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.saved = entity
	return nil
}

func (r *fakeVerificationCodeRepo) FindLatestByUserIDForUpdate(context.Context, uuid.UUID, verificationcode.Purpose) (*verificationcode.VerificationCode, error) {
	r.findLatestCalled = true
	if r.findLatestErr != nil {
		return nil, r.findLatestErr
	}
	if r.saved == nil {
		return nil, verificationcode.ErrNotFound
	}
	return r.saved, nil
}

func (r *fakeVerificationCodeRepo) FindByCodeHashForUpdate(context.Context, string, verificationcode.Purpose) (*verificationcode.VerificationCode, error) {
	r.findByHashCalled = true
	if r.findByHashErr != nil {
		return nil, r.findByHashErr
	}
	if r.byHash != nil {
		return r.byHash, nil
	}
	if r.saved == nil {
		return nil, verificationcode.ErrNotFound
	}
	return r.saved, nil
}

func (r *fakeVerificationCodeRepo) MarkAsUsed(context.Context, uuid.UUID, time.Time) error {
	r.markAsUsedCalled = true
	return r.markAsUsedErr
}

func (r *fakeVerificationCodeRepo) InvalidatePreviousActiveCodes(context.Context, uuid.UUID, verificationcode.Purpose) error {
	r.invalidated = true
	return r.invalidateErr
}

type fakePasswordHasher struct {
	hashErr             error
	compareErr          error
	compareCalled       int
	lastCompareHash     string
	lastComparePassword string
}

func (h *fakePasswordHasher) Hash(password string) (string, error) {
	if h.hashErr != nil {
		return "", h.hashErr
	}
	return "hashed:" + password, nil
}

func (h *fakePasswordHasher) Compare(hashedPassword, password string) error {
	h.compareCalled++
	h.lastCompareHash = hashedPassword
	h.lastComparePassword = password
	return h.compareErr
}

type fakeTaskProducer struct {
	err                   error
	enqueued              []ports.RegisterVerificationEmailPayload
	enqueuedPasswordReset []ports.PasswordResetEmailPayload
}

func (p *fakeTaskProducer) EnqueueRegisterVerificationEmailTask(_ context.Context, payload ports.RegisterVerificationEmailPayload) error {
	if p.err != nil {
		return p.err
	}
	p.enqueued = append(p.enqueued, payload)
	return nil
}

func (p *fakeTaskProducer) EnqueuePasswordResetEmailTask(_ context.Context, payload ports.PasswordResetEmailPayload) error {
	if p.err != nil {
		return p.err
	}
	p.enqueuedPasswordReset = append(p.enqueuedPasswordReset, payload)
	return nil
}

type fakeJWTAuth struct {
	token *ports.AccessToken
	err   error
}

func (j *fakeJWTAuth) Issue(uuid.UUID) (*ports.AccessToken, error) {
	if j.err != nil {
		return nil, j.err
	}
	if j.token != nil {
		return j.token, nil
	}
	now := time.Now().UTC()
	return &ports.AccessToken{
		Token:     "access-token",
		ExpiresIn: 900,
		IssuedAt:  now.Unix(),
		ExpiresAt: now.Add(15 * time.Minute).Unix(),
	}, nil
}

func (j *fakeJWTAuth) Verify(string) (*ports.Principal, error) {
	return nil, nil
}

type fakeOpaqueTokenGenerator struct {
	raw        string
	hash       []byte
	genErr     error
	hashCalled int
	lastHashed string
}

func (g *fakeOpaqueTokenGenerator) Generate() (string, []byte, error) {
	if g.genErr != nil {
		return "", nil, g.genErr
	}
	raw := g.raw
	if raw == "" {
		raw = "new-raw-token"
	}
	h := g.hash
	if len(h) == 0 {
		h = []byte("new-hash")
	}
	return raw, h, nil
}

func (g *fakeOpaqueTokenGenerator) Hash(raw string) []byte {
	g.hashCalled++
	g.lastHashed = raw
	return []byte("hash:" + raw)
}

type fakeRefreshTokenRepo struct {
	token             *refreshtoken.RefreshToken
	created           *refreshtoken.RefreshToken
	findErr           error
	createErr         error
	revokeErr         error
	revokeFamilyErr   error
	revokeAllErr      error
	revokedID         uuid.UUID
	revokedCalled     bool
	revokedFamilyID   uuid.UUID
	revokedFamilyCall bool
	revokedAllUserID  uuid.UUID
	revokedAllCalled  bool
}

func (r *fakeRefreshTokenRepo) Create(_ context.Context, entity *refreshtoken.RefreshToken) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.created = entity
	return nil
}

func (r *fakeRefreshTokenRepo) FindByTokenHashForUpdate(context.Context, []byte) (*refreshtoken.RefreshToken, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	if r.token == nil {
		return nil, refreshtoken.ErrNotFound
	}
	return r.token, nil
}

func (r *fakeRefreshTokenRepo) Revoke(_ context.Context, id uuid.UUID, _ time.Time) error {
	r.revokedCalled = true
	r.revokedID = id
	return r.revokeErr
}

func (r *fakeRefreshTokenRepo) RevokeByFamilyID(_ context.Context, familyID uuid.UUID, _ time.Time) error {
	r.revokedFamilyCall = true
	r.revokedFamilyID = familyID
	return r.revokeFamilyErr
}

func (r *fakeRefreshTokenRepo) RevokeAllByUserID(_ context.Context, userID uuid.UUID, _ time.Time) error {
	r.revokedAllCalled = true
	r.revokedAllUserID = userID
	return r.revokeAllErr
}

func mustNewVerifiedUser(email string) *user.User {
	u, err := user.NewUser(email, "alice123", "hashed:password123")
	if err != nil {
		panic(err)
	}
	now := time.Now().UTC()
	u.EmailVerifiedAt = &now
	return u
}
