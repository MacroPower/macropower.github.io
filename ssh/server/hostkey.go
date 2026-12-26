package server

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	gossh "golang.org/x/crypto/ssh"
)

// HostKey returns the private key in the file at path. It creates an Ed25519
// key there, readable only by the owner, when the file does not exist.
func HostKey(path string) (gossh.Signer, error) {
	b, err := os.ReadFile(path) //nolint:gosec // The operator names the file.
	if errors.Is(err, fs.ErrNotExist) {
		b, err = createHostKey(path)
	}

	if err != nil {
		return nil, fmt.Errorf("host key: %w", err)
	}

	signer, err := gossh.ParsePrivateKey(b)
	if err != nil {
		return nil, fmt.Errorf("host key %s: %w", path, err)
	}

	return signer, nil
}

// HostKeyFromEnv returns the private key in the environment variable name. It
// never creates a key, so that a server without its key does not start with
// another one.
func HostKeyFromEnv(name string) (gossh.Signer, error) {
	key := os.Getenv(name)
	if key == "" {
		return nil, fmt.Errorf("host key: environment variable %s is not set", name)
	}

	signer, err := gossh.ParsePrivateKey([]byte(key))
	if err != nil {
		return nil, fmt.Errorf("host key in environment variable %s: %w", name, err)
	}

	return signer, nil
}

func createHostKey(path string) ([]byte, error) {
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate key: %w", err)
	}

	block, err := gossh.MarshalPrivateKey(key, "")
	if err != nil {
		return nil, fmt.Errorf("encode key: %w", err)
	}

	b := pem.EncodeToMemory(block)

	err = os.MkdirAll(filepath.Dir(path), 0o700)
	if err != nil {
		return nil, fmt.Errorf("create directory: %w", err)
	}

	//nolint:gosec // The operator names the file.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, fmt.Errorf("create file: %w", err)
	}

	_, err = f.Write(b)

	return b, errors.Join(err, f.Close())
}
