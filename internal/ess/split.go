package ess

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/adler32"
	"os"

	"github.com/trew/ess/third_party/shamir"
)

var ErrSecretTooLong = errors.New("secret is too long, must be 64 bytes or less")
var ErrSecretContainsNullByte = errors.New("secret cannot contain null bytes")

const SecretLength = 64

func Split(secret string, partCount int, threshold int) ([]string, error) {
	if len(secret) > SecretLength {
		return nil, ErrSecretTooLong
	}
	for _, b := range secret {
		if b == 0 {
			return nil, ErrSecretContainsNullByte
		}
	}
	secretBytes, err := padSecret([]byte(secret))
	if err != nil {
		return nil, err
	}
	secretBytes = append(secretBytes, getChecksumBytes(secretBytes)...)

	parts, err := shamir.Split(secretBytes, partCount, threshold)
	if err != nil {
		return nil, fmt.Errorf("failed to split secret: %v", err)
	}

	partStrings := make([]string, len(parts))
	for i, part := range parts {
		partStrings[i] = encode(part)
	}

	return partStrings, nil
}

func WritePartsToFile(parts []string, outdir string) error {
	for i, part := range parts {
		destination := fmt.Sprintf("%s/ess_part_%d.txt", outdir, i+1)
		if err := os.WriteFile(destination, []byte(part), 0600); err != nil {
			return fmt.Errorf("failed to write part %d to file: %v", i+1, err)
		}
	}
	return nil
}

func padSecret(secret []byte) ([]byte, error) {
	if len(secret) < SecretLength {
		padding := make([]byte, SecretLength-len(secret))
		_, err := rand.Read(padding)
		if err != nil {
			return nil, fmt.Errorf("failed to generate padding: %v", err)
		}
		// first byte of padding is 0 and acts as a padding separator
		padding[0] = byte(0)
		secret = append(secret, padding...)
	}
	return secret, nil
}

func getChecksumBytes(bytes []byte) []byte {
	checksum := adler32.Checksum(bytes)
	checksumBytes := make([]byte, 4)
	binary.LittleEndian.PutUint32(checksumBytes, checksum)
	return checksumBytes
}

func encode(part []byte) string {
	return base64.RawURLEncoding.EncodeToString(part)
}
