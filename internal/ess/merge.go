package ess

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/adler32"
	"os"

	"github.com/trew/ess/third_party/shamir"
)

func Merge(parts []string) (string, error) {
	partsBytes := make([][]byte, len(parts))
	for i, arg := range parts {
		decoded, err := decode(arg)
		if err != nil {
			return "", fmt.Errorf("failed to decode secret: %v", err)
		}
		partsBytes[i] = decoded
	}
	merged, err := shamir.Combine(partsBytes)
	if err != nil {
		return "", fmt.Errorf("failed to merge secret: %v", err)
	}

	// ensure checksum is extractable
	if len(merged) < 4 {
		return "", fmt.Errorf("failed to merge secret: parts are too short")
	}

	secretWithPadding := merged[0 : len(merged)-4]
	checksumBytes := merged[len(merged)-4:]
	expectedChecksum := binary.LittleEndian.Uint32(checksumBytes)
	checksum := adler32.Checksum(secretWithPadding)

	if expectedChecksum != checksum {
		return "", fmt.Errorf("failed to merge secret with the given parts")
	}

	secret, err := extractSecret(secretWithPadding)
	if err != nil {
		return "", err
	}

	return string(secret), nil
}

var ErrSecretPaddingSeparatorNotFound = errors.New("failed to find padding separator in secret")

func findPaddingSeparatorIndex(secretWithPadding []byte) (int, error) {
	for i, b := range secretWithPadding {
		if b == 0 {
			return i, nil
		}
	}
	return -1, ErrSecretPaddingSeparatorNotFound
}

func extractSecret(secretWithPadding []byte) ([]byte, error) {
	paddingSeparatorIndex, err := findPaddingSeparatorIndex(secretWithPadding)
	if err != nil {
		return nil, err
	}
	return secretWithPadding[:paddingSeparatorIndex], nil
}

func ReadPartsFromFile(filePaths []string) ([]string, error) {
	parts := make([]string, len(filePaths))
	for i, filePath := range filePaths {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to read file %s: %v", filePath, err)
		}
		parts[i] = string(data)
	}
	return parts, nil
}

func decode(part string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(part)
}
