package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/repository"
)

const (
	// SessionTTL adalah masa berlaku cookie sesi staf.
	SessionTTL = 8 * time.Hour

	sessionTokenVersion = "v1"

	// dummyPasswordHash dipakai agar percobaan login dengan username tidak dikenal
	// tetap menjalankan bcrypt, sehingga waktu respons tidak membocorkan keberadaan user.
	dummyPasswordHash = "$2a$10$sODMyOejngvYMY5BRVRnMeVN7jkHKvtDF5VkEnrOa0qCvZRNxD89W"
)

var (
	// ErrInvalidCredentials dipakai untuk username/password salah maupun user nonaktif.
	ErrInvalidCredentials = errors.New("username atau password salah")

	// ErrInvalidSession dipakai untuk cookie sesi yang rusak, tamper, atau kedaluwarsa.
	ErrInvalidSession = errors.New("sesi tidak valid")

	// ErrAuthUnavailable dipakai bila database belum siap atau query gagal.
	ErrAuthUnavailable = errors.New("layanan login belum tersedia")
)

// UserStore adalah bagian repository user yang dibutuhkan AuthService.
type UserStore interface {
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	FindByID(ctx context.Context, id int64) (*model.User, error)
}

// AuthService menangani login staf dan token sesi bertanda tangan.
type AuthService struct {
	store  UserStore
	secret []byte
	ttl    time.Duration
}

// NewAuthService membuat service autentikasi dengan secret penanda tangan cookie.
func NewAuthService(store UserStore, secret string) *AuthService {
	return &AuthService{
		store:  store,
		secret: []byte(secret),
		ttl:    SessionTTL,
	}
}

// Login memvalidasi kredensial dan mengembalikan user beserta token sesi.
func (s *AuthService) Login(ctx context.Context, username, password string) (*model.User, string, error) {
	if s == nil || s.store == nil {
		return nil, "", ErrAuthUnavailable
	}

	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, "", ErrInvalidCredentials
	}

	user, err := s.store.FindByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			_ = CheckPassword(password, dummyPasswordHash)
			return nil, "", ErrInvalidCredentials
		}
		return nil, "", fmt.Errorf("%w: %v", ErrAuthUnavailable, err)
	}
	if user == nil {
		_ = CheckPassword(password, dummyPasswordHash)
		return nil, "", ErrInvalidCredentials
	}

	if !user.Aktif {
		_ = CheckPassword(password, user.PasswordHash)
		return nil, "", ErrInvalidCredentials
	}
	if err := CheckPassword(password, user.PasswordHash); err != nil {
		return nil, "", ErrInvalidCredentials
	}

	token, err := s.issueToken(user.ID)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrAuthUnavailable, err)
	}
	return user, token, nil
}

// Authenticate memvalidasi token lalu mengambil ulang user agar perubahan role
// atau status nonaktif langsung berlaku.
func (s *AuthService) Authenticate(ctx context.Context, token string) (*model.User, error) {
	if s == nil || s.store == nil {
		return nil, ErrAuthUnavailable
	}

	userID, err := s.parseToken(token)
	if err != nil {
		return nil, err
	}

	user, err := s.store.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidSession
		}
		return nil, fmt.Errorf("%w: %v", ErrAuthUnavailable, err)
	}
	if user == nil || !user.Aktif {
		return nil, ErrInvalidSession
	}
	return user, nil
}

func (s *AuthService) issueToken(userID int64) (string, error) {
	exp := time.Now().Add(s.ttl).Unix()
	payload := fmt.Sprintf("%s:%d:%d", sessionTokenVersion, userID, exp)
	signature := s.sign(payload)

	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." +
		base64.RawURLEncoding.EncodeToString(signature), nil
}

func (s *AuthService) parseToken(token string) (int64, error) {
	if s == nil || token == "" {
		return 0, ErrInvalidSession
	}

	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return 0, ErrInvalidSession
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return 0, ErrInvalidSession
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0, ErrInvalidSession
	}
	if !hmac.Equal(signature, s.sign(string(payload))) {
		return 0, ErrInvalidSession
	}

	fields := strings.Split(string(payload), ":")
	if len(fields) != 3 || fields[0] != sessionTokenVersion {
		return 0, ErrInvalidSession
	}

	userID, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil || userID <= 0 {
		return 0, ErrInvalidSession
	}
	exp, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil || time.Now().Unix() >= exp {
		return 0, ErrInvalidSession
	}

	return userID, nil
}

func (s *AuthService) sign(payload string) []byte {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte("session:" + payload))
	return mac.Sum(nil)
}

// HashPassword menghasilkan hash bcrypt untuk password staf.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword membandingkan password dengan hash bcrypt yang tersimpan.
func CheckPassword(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
