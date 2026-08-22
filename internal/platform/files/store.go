package files

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Metadata struct {
	Name      string
	MIME      string
	Size      int64
	Digest    string
	ObjectKey string
}

type LocalStore struct {
	root       string
	maxBytes   int64
	extensions map[string]struct{}
	mimes      map[string]struct{}
}

func NewLocalStore(root string, maxBytes int64) *LocalStore {
	return &LocalStore{
		root: root, maxBytes: maxBytes,
		extensions: map[string]struct{}{".csv": {}, ".json": {}},
		mimes:      map[string]struct{}{"text/csv": {}, "application/json": {}},
	}
}

func (s *LocalStore) Put(ctx context.Context, name, mime string, reader io.Reader) (Metadata, error) {
	if _, ok := s.extensions[strings.ToLower(filepath.Ext(name))]; !ok {
		return Metadata{}, errors.New("file extension is not allowed")
	}
	if _, ok := s.mimes[mime]; !ok {
		return Metadata{}, errors.New("MIME type is not allowed")
	}
	if err := os.MkdirAll(s.root, 0o750); err != nil {
		return Metadata{}, err
	}
	temp, err := os.CreateTemp(s.root, ".upload-*")
	if err != nil {
		return Metadata{}, err
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(temp, hash), io.LimitReader(reader, s.maxBytes+1))
	closeErr := temp.Close()
	if err != nil {
		return Metadata{}, err
	}
	if closeErr != nil {
		return Metadata{}, closeErr
	}
	if written > s.maxBytes {
		return Metadata{}, errors.New("file exceeds configured size limit")
	}
	digest := hex.EncodeToString(hash.Sum(nil))
	objectKey := digest + strings.ToLower(filepath.Ext(name))
	if err := os.Rename(tempName, filepath.Join(s.root, objectKey)); err != nil {
		return Metadata{}, err
	}
	return Metadata{Name: filepath.Base(name), MIME: mime, Size: written, Digest: digest, ObjectKey: objectKey}, ctx.Err()
}

func (s *LocalStore) Open(ctx context.Context, objectKey string) (*os.File, error) {
	if filepath.Base(objectKey) != objectKey || strings.Contains(objectKey, "..") {
		return nil, errors.New("invalid object key")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return os.Open(filepath.Join(s.root, objectKey))
}
