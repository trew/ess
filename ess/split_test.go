package ess

import (
	"crypto/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// This is the resulting length of a byte array containing a secret, padding and checksum, after being encoded with raw
// base64 url encoding.
// The length is calculated as follows:
// - Secret with padding + Checksum = 64 + 4 = 68 bytes
// - Base64 encoding = 68 * 4/3 = 90.6667 => multiple of 4 => 92 bytes
const EncodedLength = 92

func TestSplit_Short(t *testing.T) {
	parts, err := Split("my-secret", 3, 2)
	require.NoError(t, err)

	assert.Len(t, parts, 3)
	for _, part := range parts {
		assert.Len(t, part, EncodedLength)
	}
}

func TestSplit_Long(t *testing.T) {
	maxLengthSecret := make([]byte, SecretLength)
	_, err := rand.Read(maxLengthSecret)
	require.NoError(t, err)

	parts, err := Split(string(maxLengthSecret), 3, 2)
	require.NoError(t, err)

	assert.Len(t, parts, 3)
	for _, part := range parts {
		assert.Len(t, part, EncodedLength)
	}
}

func TestSplit_TooLong(t *testing.T) {
	maxLengthSecret := make([]byte, SecretLength+1)
	_, err := rand.Read(maxLengthSecret)
	require.NoError(t, err)

	_, err = Split(string(maxLengthSecret), 3, 2)

	assert.ErrorIs(t, err, ErrSecretTooLong)
}
