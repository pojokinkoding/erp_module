package lib

import (
	"errors"

	"github.com/o1egl/paseto"
)

/*
Name : PasetoToken Struct
Desc : PasetoToken Token handle
This struct contains
 1. GenerateToken(payload) (string, error)
 2. VerifyToken(token) (interface, error)
 3. GenerateRefreshToken(payload) (string, error)
 4. VerifyRefreshToken(token) (interface, error)
*/
type PasetoToken struct {
	paseto *paseto.V2
}

func NewPasetoToken() *PasetoToken {
	return &PasetoToken{
		paseto: paseto.NewV2(),
	}
}
func Init() *PasetoToken {
	return &PasetoToken{
		paseto: paseto.NewV2(),
	}
}

func (pt *PasetoToken) GenerateTokenAccess(pasetoEncryptionKey string, payload interface{}) (string, error) {
	token, err := pt.paseto.Encrypt([]byte(pasetoEncryptionKey), payload, nil)
	return token, err
}

func (pt *PasetoToken) VerifyTokenAcceess(pasetoEncryptionKey string, token string, payload interface{}) error {
	err := pt.paseto.Decrypt(token, []byte(pasetoEncryptionKey), payload, nil)
	if err != nil {
		return errors.New("token is invalid")
	}

	return nil
}
