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

	// PinLength adalah jumlah digit PIN staf.
	PinLength = 6

	// dummyPinHash dipakai agar percobaan PIN yang tidak cocok tetap menjalankan
	// bcrypt, sehingga waktu respons tidak membocorkan apakah PIN ada.
	dummyPinHash = "$2a$10$sODMyOejngvYMY5BRVRnMeVN7jkHKvtDF5VkEnrOa0qCvZRNxD89W"
)

var (
	// ErrInvalidCredentials dipakai untuk PIN salah maupun user nonaktif.
	ErrInvalidCredentials = errors.New("PIN salah")

	// ErrInvalidSession dipakai untuk cookie sesi yang rusak, tamper, atau kedaluwarsa.
	ErrInvalidSession = errors.New("sesi tidak valid")

	// ErrAuthUnavailable dipakai bila database belum siap atau query gagal.
	ErrAuthUnavailable = errors.New("layanan login belum tersedia")
)

// UserStore adalah bagian repository user yang dibutuhkan AuthService.
type UserStore interface {
	ListActive(ctx context.Context) ([]*model.User, error)
	FindByID(ctx context.Context, id int64) (*model.User, error)
}

// AuthService menangani login staf lewat PIN dan token sesi bertanda tangan.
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

// LoginByPIN mencocokkan PIN dengan staf aktif dan mengembalikan user beserta
// token sesi. Karena PIN di-hash bcrypt, pencocokan dilakukan per user aktif.
func (s *AuthService) LoginByPIN(ctx context.Context, pin string) (*model.User, string, error) {
	if s == nil || s.store == nil {
		return nil, "", ErrAuthUnavailable
	}

	pin = strings.TrimSpace(pin)
	if !validPIN(pin) {
		return nil, "", ErrInvalidCredentials
	}

	users, err := s.store.ListActive(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrAuthUnavailable, err)
	}

	var matched *model.User
	for _, user := range users {
		if user == nil {
			continue
		}
		if CheckPIN(pin, user.PinHash) == nil {
			matched = user
		}
	}
	if matched == nil {
		_ = CheckPIN(pin, dummyPinHash)
		return nil, "", ErrInvalidCredentials
	}

	token, err := s.issueToken(matched.ID)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrAuthUnavailable, err)
	}
	return matched, token, nil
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

// validPIN memastikan PIN tepat PinLength digit angka.
func validPIN(pin string) bool {
	if len(pin) != PinLength {
		return false
	}
	for _, r := range pin {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// HashPIN menghasilkan hash bcrypt untuk PIN staf.
func HashPIN(pin string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPIN membandingkan PIN dengan hash bcrypt yang tersimpan.
func CheckPIN(pin, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pin))
}
