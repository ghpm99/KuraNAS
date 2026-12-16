package vault

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"math/big"
	"strings"
)

const (
	recoveryCodeCount      = 10
	recoveryCodeGroupSize  = 4
	recoveryCodeAlphabet   = "abcdefghjkmnpqrstuvwxyz23456789"
	recoveryCodeSaltBytes  = 16
	recoveryCodeGroupCount = 2
)

func normalizeRecoveryCode(code string) string {
	return strings.ToLower(strings.TrimSpace(code))
}

func hashRecoveryCode(salt []byte, code string) []byte {
	digest := sha256.Sum256(append(append([]byte{}, salt...), []byte(normalizeRecoveryCode(code))...))
	return digest[:]
}

func isRecoveryCodeMatch(model RecoveryCodeModel, code string) bool {
	return subtle.ConstantTimeCompare(model.CodeHash, hashRecoveryCode(model.Salt, code)) == 1
}

func randomRecoveryCode() (string, error) {
	groups := make([]string, recoveryCodeGroupCount)
	alphabetSize := big.NewInt(int64(len(recoveryCodeAlphabet)))
	for groupIndex := range groups {
		var group strings.Builder
		for position := 0; position < recoveryCodeGroupSize; position++ {
			index, err := rand.Int(rand.Reader, alphabetSize)
			if err != nil {
				return "", fmt.Errorf("vault: generate recovery code: %w", err)
			}
			group.WriteByte(recoveryCodeAlphabet[index.Int64()])
		}
		groups[groupIndex] = group.String()
	}
	return strings.Join(groups, "-"), nil
}

func generateRecoveryCodeSet() (plainCodes []string, models []RecoveryCodeModel, err error) {
	for index := 0; index < recoveryCodeCount; index++ {
		plainCode, codeErr := randomRecoveryCode()
		if codeErr != nil {
			return nil, nil, codeErr
		}

		salt := make([]byte, recoveryCodeSaltBytes)
		if _, saltErr := rand.Read(salt); saltErr != nil {
			return nil, nil, fmt.Errorf("vault: generate recovery code salt: %w", saltErr)
		}

		plainCodes = append(plainCodes, plainCode)
		models = append(models, RecoveryCodeModel{Salt: salt, CodeHash: hashRecoveryCode(salt, plainCode)})
	}
	return plainCodes, models, nil
}
