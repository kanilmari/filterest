// deleted_storage_retention.go
// Permanently removes media that has been in the deleted-media archive for longer than 90 days (owner decision K112).
// Bridges the daily automatic retention round and the archive that row, picture and dataset deletions fill.
// Exists so a privacy notice can state when a deleted row's pictures disappear for good.
package storagecleanup

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"easelect/backend/core_components/runtimepaths"
)

const (
	// DeletedStorageRetention is how long archived media is kept: the same 90 days
	// as logs and backups (owner decision K112, 7.12.2026).
	DeletedStorageRetention = 90 * 24 * time.Hour
	// deletedStorageRetentionStartFile records, at the archive root, when this rule
	// first ran. Files archived earlier carry their upload time rather than their
	// archival time, so they count from this moment instead.
	deletedStorageRetentionStartFile = ".filterest_deleted_storage_retention_started"
	// An empty folder younger than this may be one the mover has just created for
	// an incoming file, so it stays until a later round.
	deletedStorageEmptyFolderGrace = time.Hour
)

// DeletedStorageRetentionResult counts what one round did. It never names files.
type DeletedStorageRetentionResult struct {
	RemovedFiles   int
	RemovedFolders int
	SkippedEntries int
	Failures       int
}

// PruneExpiredDeletedStorage removes archived files whose archival time is more
// than DeletedStorageRetention before now, then the folders that leave empty.
//
// A file's archival time is its modification time: the mover sets it on every
// file it moves (stampStorageArchiveFiles), and a rename alone would keep the
// upload time. A file the mover merged into an older folder therefore keeps its
// own clock. Only top-level folders named by a dataset number are read, which
// covers deleted rows, deleted gallery pictures and deleted datasets; the shared
// picture library (storage_deleted/media, K74), other folders and files at the
// root are never touched. Links and special files are neither followed nor
// removed.
func PruneExpiredDeletedStorage(now time.Time) (DeletedStorageRetentionResult, error) {
	var result DeletedStorageRetentionResult
	configuredRoot := runtimepaths.Current().StorageDeletedRoot
	if _, err := os.Lstat(configuredRoot); errors.Is(err, fs.ErrNotExist) {
		return result, nil
	}
	root, err := resolveStorageRootDirectory(configuredRoot, false)
	if err != nil {
		return result, err
	}
	started, err := deletedStorageRetentionStart(root, now)
	if err != nil {
		return result, err
	}
	sweep := deletedStorageSweep{started: started, cutoff: now.Add(-DeletedStorageRetention), now: now, result: &result}

	entries, err := os.ReadDir(root)
	if err != nil {
		return result, fmt.Errorf("read deleted-storage root: %w", err)
	}
	for _, entry := range entries {
		if !isDatasetStorageFolderName(entry.Name()) {
			continue
		}
		// Only a real folder is an archived dataset; a file, link or special
		// entry with a dataset number as its name is left alone.
		if !entry.IsDir() {
			result.SkippedEntries++
			continue
		}
		sweep.visit(filepath.Join(root, entry.Name()))
	}
	return result, nil
}

type deletedStorageSweep struct {
	started, cutoff, now time.Time
	result               *DeletedStorageRetentionResult
}

// visit handles one entry and reports whether it is gone afterwards.
func (s deletedStorageSweep) visit(path string) bool {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return true
	}
	if err != nil {
		s.result.Failures++
		return false
	}
	switch {
	case info.Mode()&os.ModeSymlink != 0 || (!info.IsDir() && !info.Mode().IsRegular()):
		s.result.SkippedEntries++
		return false
	case info.IsDir():
		return s.visitFolder(path, info.ModTime())
	}
	archivedAt := info.ModTime()
	if archivedAt.Before(s.started) {
		archivedAt = s.started
	}
	if !archivedAt.Before(s.cutoff) {
		return false
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		s.result.Failures++
		return false
	}
	s.result.RemovedFiles++
	return true
}

// visitFolder removes a folder that is empty after its contents were visited,
// unless it changed within the grace period before this round began.
func (s deletedStorageSweep) visitFolder(path string, changedBeforeRound time.Time) bool {
	entries, err := os.ReadDir(path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			s.result.Failures++
		}
		return errors.Is(err, fs.ErrNotExist)
	}
	remaining := 0
	for _, entry := range entries {
		if !s.visit(filepath.Join(path, entry.Name())) {
			remaining++
		}
	}
	if remaining > 0 || s.now.Sub(changedBeforeRound) < deletedStorageEmptyFolderGrace {
		return false
	}
	// os.Remove never removes a folder that gained an entry in the meantime.
	if err := os.Remove(path); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return true
		}
		if !errors.Is(err, syscall.ENOTEMPTY) && !errors.Is(err, syscall.EEXIST) {
			s.result.Failures++
		}
		return false
	}
	s.result.RemovedFolders++
	return true
}

// deletedStorageRetentionStart reads when this rule first ran, recording now on
// the first round. A damaged record restarts the count, which only keeps files
// longer; a linked or non-regular record stops the round.
func deletedStorageRetentionStart(root string, now time.Time) (time.Time, error) {
	path := filepath.Join(root, deletedStorageRetentionStartFile)
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return writeDeletedStorageRetentionStart(path, now, os.O_EXCL)
	case err != nil:
		return time.Time{}, fmt.Errorf("inspect deleted-storage retention start: %w", err)
	case !info.Mode().IsRegular():
		return time.Time{}, fmt.Errorf("deleted-storage retention start is not a regular file")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return time.Time{}, fmt.Errorf("read deleted-storage retention start: %w", err)
	}
	started, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(string(content)))
	if err != nil {
		return writeDeletedStorageRetentionStart(path, now, os.O_TRUNC)
	}
	return started, nil
}

func writeDeletedStorageRetentionStart(path string, now time.Time, mode int) (time.Time, error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|mode|syscall.O_NOFOLLOW, 0640)
	if errors.Is(err, fs.ErrExist) {
		// Another round recorded it first.
		return deletedStorageRetentionStart(filepath.Dir(path), now)
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("record deleted-storage retention start: %w", err)
	}
	_, writeErr := file.WriteString(now.UTC().Format(time.RFC3339Nano))
	if closeErr := file.Close(); writeErr == nil {
		writeErr = closeErr
	}
	if writeErr != nil {
		return time.Time{}, fmt.Errorf("record deleted-storage retention start: %w", writeErr)
	}
	return now, nil
}

// storageArchiveChtimes sets a file's times; tests replace it to simulate a file
// this process may move but not re-time.
var storageArchiveChtimes = os.Chtimes

// stampStorageArchiveFiles records archivedAt as the modification time of every
// regular file under path, which the mover has just installed in the archive.
// Folders are not stamped: the sweep reads only files' times. A failure leaves
// the file with an older time, so it is logged by the caller's error path.
func stampStorageArchiveFiles(path string, archivedAt time.Time) error {
	return filepath.WalkDir(path, func(entryPath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		return storageArchiveChtimes(entryPath, archivedAt, archivedAt)
	})
}
