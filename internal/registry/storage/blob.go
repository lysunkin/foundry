package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/foundry/registry/internal/oci"
)

var (
	// ErrBlobNotFound is returned when a blob does not exist.
	ErrBlobNotFound = errors.New("blob not found")
	// ErrInvalidDigest is returned for malformed or unsupported digests.
	ErrInvalidDigest = errors.New("invalid digest")
	// ErrDigestMismatch is returned when content does not hash to the expected digest.
	ErrDigestMismatch = errors.New("digest mismatch")
	// ErrSizeMismatch is returned when content length differs from the expected size.
	ErrSizeMismatch = errors.New("size mismatch")
)

// BlobInfo describes a stored blob.
type BlobInfo struct {
	Size    int64
	ModTime time.Time
}

// FilesystemBlobStore stores blobs on disk, sharded by the first two hex chars
// of the digest — identical to Git's object layout.
//
//	data/blobs/sha256/ab/abcdef1234...
//
// Writes go to a temp file in the store root and are atomically renamed into
// place, so readers never observe partial blobs. Because blobs are
// content-addressed, concurrent writers of the same digest produce identical
// files and the last rename wins harmlessly; no locking is required.
type FilesystemBlobStore struct {
	root  string
	usage *Usage // nil: no accounting
}

// NewFilesystemBlobStore creates a store rooted at dir/blobs.
func NewFilesystemBlobStore(dir string, opts ...Option) (*FilesystemBlobStore, error) {
	root := filepath.Join(dir, "blobs", "sha256")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("blob store init: %w", err)
	}
	return &FilesystemBlobStore{root: root, usage: applyOptions(opts).usage}, nil
}

// Put streams r to a temp file, computes its sha256, then atomically renames
// it to the final path. This is safe for concurrent and interrupted writes.
// The copy stops with ctx.Err() once ctx is done, and nothing is committed.
func (s *FilesystemBlobStore) Put(ctx context.Context, r io.Reader) (string, int64, error) {
	return s.put(ctx, r, "")
}

// PutVerified stores r only if it hashes to expected. Cancellation behaves as
// for Put.
func (s *FilesystemBlobStore) PutVerified(ctx context.Context, r io.Reader, expected string) (int64, error) {
	if !oci.ValidDigest(expected) {
		return 0, ErrInvalidDigest
	}
	_, size, err := s.put(ctx, r, expected)
	return size, err
}

func (s *FilesystemBlobStore) put(ctx context.Context, r io.Reader, expected string) (string, int64, error) {
	tmp, err := os.CreateTemp(s.root, "upload-*.tmp")
	if err != nil {
		return "", 0, fmt.Errorf("blob tmp: %w", err)
	}
	tmpName := tmp.Name()
	qw := &quotaWriter{w: tmp, u: s.usage}
	committed := false
	defer func() {
		if !committed {
			// Best effort: a leftover temp file is counted until GC's
			// RemoveStaleTemp deletes it.
			_ = s.usage.removeFile(tmpName, qw.added)
		}
	}()

	h := sha256.New()
	size, err := copyContext(ctx, io.MultiWriter(qw, h), r)
	if err != nil {
		tmp.Close()
		return "", 0, fmt.Errorf("blob write: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return "", 0, fmt.Errorf("blob sync: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", 0, fmt.Errorf("blob close: %w", err)
	}

	digest := "sha256:" + hex.EncodeToString(h.Sum(nil))
	if expected != "" && digest != expected {
		return "", 0, fmt.Errorf("%w: expected %s, got %s", ErrDigestMismatch, expected, digest)
	}

	if err := s.commit(tmpName, digest, size); err != nil {
		return "", 0, err
	}
	committed = true
	return digest, size, nil
}

// PutAt verifies the file at tempPath against digest (and expectedSize, when
// expectedSize >= 0) and moves it into the store. Used to finalise chunked
// uploads. On ErrDigestMismatch/ErrSizeMismatch the temp file is left in place
// for the caller to clean up.
func (s *FilesystemBlobStore) PutAt(digest string, tempPath string, expectedSize int64) error {
	if !oci.ValidDigest(digest) {
		return ErrInvalidDigest
	}
	f, err := os.Open(tempPath)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(h, f)
	f.Close()
	if err != nil {
		return err
	}
	if expectedSize >= 0 && n != expectedSize {
		return fmt.Errorf("%w: expected %d bytes, got %d", ErrSizeMismatch, expectedSize, n)
	}
	got := "sha256:" + hex.EncodeToString(h.Sum(nil))
	if got != digest {
		return fmt.Errorf("%w: expected %s, got %s", ErrDigestMismatch, digest, got)
	}
	return s.commit(tempPath, digest, n)
}

// commit moves src (size bytes, already accounted) to digest's path, or
// removes it if the blob is already stored and refreshes its mtime so the GC
// grace period protects it from collection (the same grace period that
// protects freshly uploaded blobs also applies to re-uploads and mounts of an
// already-present blob).
func (s *FilesystemBlobStore) commit(src, digest string, size int64) error {
	dest, err := s.blobPath(digest)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("blob mkdir: %w", err)
	}
	// Already present — deduplicate (content is identical by definition).
	// Touch the destination so GC's grace period starts from now, protecting
	// a client that re-uploads a layer before pushing its manifest.
	if _, err := os.Stat(dest); err == nil {
		now := time.Now()
		if terr := os.Chtimes(dest, now, now); terr != nil {
			slog.Debug("blob commit: chtimes on dedup", "digest", digest, "err", terr)
		}
		return s.usage.removeFile(src, size)
	}
	if err := os.Rename(src, dest); err != nil {
		return fmt.Errorf("blob rename: %w", err)
	}
	return nil
}

// Get opens a blob for reading. The returned reader is seekable so callers can
// serve HTTP Range requests.
func (s *FilesystemBlobStore) Get(digest string) (io.ReadSeekCloser, int64, error) {
	path, err := s.blobPath(digest)
	if err != nil {
		return nil, 0, err
	}
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, 0, ErrBlobNotFound
		}
		return nil, 0, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, 0, err
	}
	return f, info.Size(), nil
}

// Stat returns size and modification time of a blob.
func (s *FilesystemBlobStore) Stat(digest string) (BlobInfo, error) {
	path, err := s.blobPath(digest)
	if err != nil {
		return BlobInfo{}, err
	}
	fi, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return BlobInfo{}, ErrBlobNotFound
		}
		return BlobInfo{}, err
	}
	return BlobInfo{Size: fi.Size(), ModTime: fi.ModTime()}, nil
}

func (s *FilesystemBlobStore) Exists(digest string) (bool, error) {
	_, err := s.Stat(digest)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, ErrBlobNotFound):
		return false, nil
	default:
		return false, err
	}
}

// Touch updates the modification time of an existing blob to now. This keeps
// the blob inside the GC grace window when a client mounts or re-uploads a
// blob that is already on disk — the same protection the grace period gives
// to freshly written blobs. Returns ErrBlobNotFound if the blob is absent.
func (s *FilesystemBlobStore) Touch(digest string) error {
	path, err := s.blobPath(digest)
	if err != nil {
		return err
	}
	now := time.Now()
	if err := os.Chtimes(path, now, now); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return ErrBlobNotFound
		}
		return err
	}
	return nil
}

// Delete removes a blob. Returns ErrBlobNotFound if it does not exist.
func (s *FilesystemBlobStore) Delete(digest string) error {
	path, err := s.blobPath(digest)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return ErrBlobNotFound
		}
		return err
	}
	if err := s.usage.removeFile(path, info.Size()); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return ErrBlobNotFound
		}
		return err
	}
	return nil
}

// AllDigests returns every stored digest (used by GC). Files that do not look
// like blobs (temp files, stray files) are ignored.
// It returns ctx.Err() if ctx is done before the walk completes.
func (s *FilesystemBlobStore) AllDigests(ctx context.Context) ([]string, error) {
	var digests []string
	err := filepath.WalkDir(s.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(s.root, path)
		if err != nil {
			return err
		}
		// rel looks like "ab/abcdef123..."
		parts := strings.Split(rel, string(filepath.Separator))
		if len(parts) != 2 {
			return nil
		}
		digest := "sha256:" + parts[1]
		if oci.ValidDigest(digest) && strings.HasPrefix(parts[1], parts[0]) {
			digests = append(digests, digest)
		}
		return nil
	})
	return digests, err
}

// RemoveStaleTemp deletes temp files older than maxAge left behind by
// interrupted Put calls. Returns the number of files removed, and ctx.Err()
// if ctx is done before all entries were examined.
func (s *FilesystemBlobStore) RemoveStaleTemp(ctx context.Context, maxAge time.Duration) (int, error) {
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return 0, err
	}
	cutoff := time.Now().Add(-maxAge)
	removed := 0
	for _, e := range entries {
		if err := ctx.Err(); err != nil {
			return removed, err
		}
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".tmp") {
			continue
		}
		info, err := e.Info()
		if err != nil || info.ModTime().After(cutoff) {
			continue
		}
		if s.usage.removeFile(filepath.Join(s.root, e.Name()), info.Size()) == nil {
			removed++
		}
	}
	return removed, nil
}

// blobPath maps a validated digest to its on-disk location. Validation here
// is the single choke point that prevents path traversal via crafted digests.
func (s *FilesystemBlobStore) blobPath(digest string) (string, error) {
	if !oci.ValidDigest(digest) {
		return "", ErrInvalidDigest
	}
	hex := strings.TrimPrefix(digest, "sha256:")
	return filepath.Join(s.root, hex[:2], hex), nil
}
