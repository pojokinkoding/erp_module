package payload

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/o1egl/paseto"
)

type TokenPayload struct {
	ID        uuid.UUID
	Username  string
	UserId    int
	IssuedAt  time.Time
	ExpiredAt time.Time
	Remember  int
}

func NewtokenPayload(id int, username string, duration time.Duration, remember int) (*TokenPayload, error) {
	tokenID, err := uuid.NewRandom()
	if err != nil {
		return nil, err
	}

	payload := &TokenPayload{
		ID:        tokenID,
		UserId:    id,
		Username:  username,
		IssuedAt:  time.Now(),
		ExpiredAt: time.Now().Add(duration),
		Remember:  remember,
	}

	return payload, nil
}

func NewTokenPayloadFromToken(pasetoEncryptionKey string, token string) (TokenPayload, error) {
	paseto := paseto.NewV2()
	TokenPayload := TokenPayload{}
	err := paseto.Decrypt(token, []byte(pasetoEncryptionKey), &TokenPayload, nil)
	if err != nil {
		return TokenPayload, err
	}

	if time.Now().After(TokenPayload.ExpiredAt) {
		return TokenPayload, errors.New("token has expired")
	}
	return TokenPayload, nil
}

func (payload *TokenPayload) GenerateToken(pasetoEncryptionKey string) (string, error) {
	paseto := paseto.NewV2()
	token, err := paseto.Encrypt([]byte(pasetoEncryptionKey), payload, nil)

	return token, err
}

// func NewTokenPayload

func (payload *TokenPayload) Valid() error {
	if time.Now().After(payload.ExpiredAt) {
		return errors.New("token has expired")
	}
	return nil
}
