package auth

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPasswordHasherHashAndVerify(t *testing.T) {
	h := NewPasswordHasher("pepper-1")

	encoded, err := h.Hash("correct horse battery staple")
	require.NoError(t, err)
	require.Contains(t, encoded, "$argon2id$")

	ok, err := h.Verify(encoded, "correct horse battery staple")
	require.NoError(t, err)
	require.True(t, ok, "correct password should verify")
}

func TestPasswordHasherRejectsWrongPassword(t *testing.T) {
	h := NewPasswordHasher("pepper-1")

	encoded, err := h.Hash("correct horse battery staple")
	require.NoError(t, err)

	ok, err := h.Verify(encoded, "wrong password")
	require.NoError(t, err)
	require.False(t, ok, "wrong password must not verify")
}

func TestPasswordHasherRejectsWrongPepper(t *testing.T) {
	encoded, err := NewPasswordHasher("pepper-1").Hash("correct horse battery staple")
	require.NoError(t, err)

	ok, err := NewPasswordHasher("pepper-2").Verify(encoded, "correct horse battery staple")
	require.NoError(t, err)
	require.False(t, ok, "a hash produced under one pepper must not verify under another")
}

func TestPasswordHasherSaltsEachHash(t *testing.T) {
	h := NewPasswordHasher("pepper-1")

	a, err := h.Hash("same password")
	require.NoError(t, err)
	b, err := h.Hash("same password")
	require.NoError(t, err)

	require.NotEqual(t, a, b, "hashing the same password twice should use a fresh random salt")

	okA, err := h.Verify(a, "same password")
	require.NoError(t, err)
	require.True(t, okA)

	okB, err := h.Verify(b, "same password")
	require.NoError(t, err)
	require.True(t, okB)
}

func TestPasswordHasherVerifyRejectsMalformedHash(t *testing.T) {
	h := NewPasswordHasher("pepper-1")

	_, err := h.Verify("not-a-valid-encoded-hash", "anything")
	require.Error(t, err)
}
