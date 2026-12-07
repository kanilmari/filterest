// deleted_storage_retention_test.go
// Proves that archived media records its own archival time and expires 90 days later (K112).
// Bridges the deleted-media mover, the retention sweep and the archive's safety boundaries.
// Exists so a privacy notice can state exactly when a deleted row's pictures disappear.
package storagecleanup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var deletedRetentionTestNow = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

func useStorageArchiveClock(t *testing.T, now time.Time) {
	t.Helper()
	original := storageArchiveClock
	storageArchiveClock = func() time.Time { return now }
	t.Cleanup(func() { storageArchiveClock = original })
}

func writeAgedFile(t *testing.T, path string, modified time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("picture bytes"), 0640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatal(err)
	}
}

func ageDirectory(t *testing.T, path string, modified time.Time) {
	t.Helper()
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatal(err)
	}
}

func assertModifiedAt(t *testing.T, path string, want time.Time) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if !info.ModTime().Equal(want) {
		t.Fatalf("%s modified at %s, want archival time %s", path, info.ModTime().UTC(), want)
	}
}

func assertExists(t *testing.T, path string, want bool) {
	t.Helper()
	_, err := os.Lstat(path)
	if want && err != nil {
		t.Fatalf("%s should remain: %v", path, err)
	}
	if !want && !os.IsNotExist(err) {
		t.Fatalf("%s should be removed, got %v", path, err)
	}
}

// A rename keeps a file's old modification time, so the mover must record the
// archival time on every file it moves, and only on those files.
func TestMovePathToDeletedStorageRecordsEachMovedFilesArchivalTime(t *testing.T) {
	for _, crossFilesystem := range []bool{false, true} {
		name := "rename"
		if crossFilesystem {
			name = "copy"
		}
		t.Run(name, func(t *testing.T) {
			withWorkingDirectory(t)
			if crossFilesystem {
				forceCrossFilesystemRename(t)
			}
			uploaded := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
			earlierArchive := time.Date(2026, 11, 1, 8, 0, 0, 0, time.UTC)
			archivedAt := deletedRetentionTestNow
			useStorageArchiveClock(t, archivedAt)

			writeAgedFile(t, filepath.Join(StorageRootDir, "104", "41", "original", "photo.jpg"), uploaded)
			writeAgedFile(t, filepath.Join(StorageRootDir, "104", "41", "thumbnail", "photo.jpg"), uploaded)
			// An earlier gallery-picture deletion already archived this file.
			earlier := filepath.Join(StorageDeletedRootDir, "104", "41", "original", "gallery.jpg")
			writeAgedFile(t, earlier, earlierArchive)

			if err := MovePathToDeletedStorage(
				filepath.Join(StorageRootDir, "104", "41"),
				filepath.Join(StorageDeletedRootDir, "104", "41"),
			); err != nil {
				t.Fatal(err)
			}
			assertModifiedAt(t, filepath.Join(StorageDeletedRootDir, "104", "41", "original", "photo.jpg"), archivedAt)
			assertModifiedAt(t, filepath.Join(StorageDeletedRootDir, "104", "41", "thumbnail", "photo.jpg"), archivedAt)
			assertModifiedAt(t, earlier, earlierArchive)
		})
	}
}

func TestPruneExpiredDeletedStorageRemovesOnlyExpiredArchivedFiles(t *testing.T) {
	root := withWorkingDirectory(t)
	// Folders created below carry the real clock; the sweep's grace period reads them.
	now := time.Now().UTC().Truncate(time.Second)
	day := 24 * time.Hour
	deleted := filepath.Join(root, StorageDeletedRootDir)
	if err := os.MkdirAll(deleted, 0750); err != nil {
		t.Fatal(err)
	}
	// Retention started long ago: archived files count from their own time.
	if err := os.WriteFile(filepath.Join(deleted, deletedStorageRetentionStartFile), []byte(now.Add(-400*day).Format(time.RFC3339Nano)), 0640); err != nil {
		t.Fatal(err)
	}
	expired := filepath.Join(deleted, "104", "41", "original", "old.jpg")
	writeAgedFile(t, expired, now.Add(-90*day-time.Second))
	kept := filepath.Join(deleted, "104", "41", "original", "fresh.jpg")
	writeAgedFile(t, kept, now.Add(-89*day))
	exactlyAtCutoff := filepath.Join(deleted, "104", "41", "original", "edge.jpg")
	writeAgedFile(t, exactlyAtCutoff, now.Add(-90*day))
	clash := filepath.Join(deleted, "104", "41", "original", "old.deleted-20260801T000000.000000000Z-1.jpg")
	writeAgedFile(t, clash, now.Add(-120*day))
	wholeRow := filepath.Join(deleted, "104", "42", "original", "a.jpg")
	writeAgedFile(t, wholeRow, now.Add(-100*day))
	droppedDataset := filepath.Join(deleted, "999", "7", "original", "b.jpg")
	writeAgedFile(t, droppedDataset, now.Add(-100*day))
	// The shared picture library (K74), other folders and root files are never touched.
	library := filepath.Join(deleted, "media", "library.jpg")
	writeAgedFile(t, library, now.Add(-1000*day))
	other := filepath.Join(deleted, "service_catalog_logos", "logo.png")
	writeAgedFile(t, other, now.Add(-1000*day))
	rootFile := filepath.Join(deleted, "notes.txt")
	writeAgedFile(t, rootFile, now.Add(-1000*day))
	// Links are never followed or removed.
	outside := filepath.Join(root, "outside", "keep.jpg")
	writeAgedFile(t, outside, now.Add(-1000*day))
	if err := os.Symlink(filepath.Dir(outside), filepath.Join(deleted, "105")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(deleted, "104", "41", "original", "link.jpg")); err != nil {
		t.Fatal(err)
	}
	// An empty folder left by an earlier sweep goes once it is older than the grace period.
	staleEmpty := filepath.Join(deleted, "104", "43", "original")
	if err := os.MkdirAll(staleEmpty, 0750); err != nil {
		t.Fatal(err)
	}
	ageDirectory(t, staleEmpty, now.Add(-2*time.Hour))
	ageDirectory(t, filepath.Dir(staleEmpty), now.Add(-2*time.Hour))
	// A folder the mover has just created may receive a file at any moment.
	newEmpty := filepath.Join(deleted, "104", "44")
	if err := os.MkdirAll(newEmpty, 0750); err != nil {
		t.Fatal(err)
	}
	ageDirectory(t, newEmpty, now.Add(-time.Minute))

	result, err := PruneExpiredDeletedStorage(now)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{
		expired: false, clash: false, wholeRow: false, droppedDataset: false,
		kept: true, exactlyAtCutoff: true, library: true, other: true, rootFile: true, outside: true,
		filepath.Join(deleted, "105"):                               true,
		filepath.Join(deleted, "104", "41", "original", "link.jpg"): true,
		staleEmpty:               false,
		filepath.Dir(staleEmpty): false,
		newEmpty:                 true,
	} {
		assertExists(t, path, want)
	}
	if result.RemovedFiles != 4 || result.SkippedEntries != 2 || result.RemovedFolders != 2 || result.Failures != 0 {
		t.Fatalf("unexpected counts: %+v", result)
	}

	// Folders this sweep emptied go on a later sweep, after the grace period.
	result, err = PruneExpiredDeletedStorage(now.Add(2 * time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		filepath.Join(deleted, "104", "42"),
		filepath.Join(deleted, "999"),
		newEmpty,
		exactlyAtCutoff, // now strictly past its 90 days
	} {
		assertExists(t, path, false)
	}
	assertExists(t, kept, true)
	if result.RemovedFiles != 1 || result.RemovedFolders != 6 {
		t.Fatalf("unexpected second-sweep counts: %+v", result)
	}
}

// Files archived before this rule existed carry their upload time, not their
// archival time. They are kept for 90 days from the first sweep instead.
func TestPruneExpiredDeletedStorageGivesEarlierArchivesTheirFull90Days(t *testing.T) {
	root := withWorkingDirectory(t)
	now := time.Now().UTC().Truncate(time.Second)
	day := 24 * time.Hour
	deleted := filepath.Join(root, StorageDeletedRootDir)
	legacy := filepath.Join(deleted, "104", "41", "original", "uploaded-2024.jpg")
	writeAgedFile(t, legacy, time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC))

	if _, err := PruneExpiredDeletedStorage(now); err != nil {
		t.Fatal(err)
	}
	assertExists(t, legacy, true)
	marker, err := os.ReadFile(filepath.Join(deleted, deletedStorageRetentionStartFile))
	if err != nil {
		t.Fatal("first sweep must record when retention started:", err)
	}
	if started, err := time.Parse(time.RFC3339Nano, string(marker)); err != nil || !started.Equal(now) {
		t.Fatalf("retention start %q (%v), want %s", marker, err, now)
	}

	// A later sweep keeps the first start time.
	if _, err := PruneExpiredDeletedStorage(now.Add(89 * day)); err != nil {
		t.Fatal(err)
	}
	assertExists(t, legacy, true)
	if _, err := PruneExpiredDeletedStorage(now.Add(90*day + time.Second)); err != nil {
		t.Fatal(err)
	}
	assertExists(t, legacy, false)
}

func TestPruneExpiredDeletedStorageWithoutArchiveDoesNothing(t *testing.T) {
	root := withWorkingDirectory(t)
	result, err := PruneExpiredDeletedStorage(deletedRetentionTestNow)
	if err != nil {
		t.Fatal(err)
	}
	if result != (DeletedStorageRetentionResult{}) {
		t.Fatalf("unexpected counts: %+v", result)
	}
	assertExists(t, filepath.Join(root, StorageDeletedRootDir), false)
}

func TestPruneExpiredDeletedStorageRefusesLinkedRetentionStart(t *testing.T) {
	root := withWorkingDirectory(t)
	deleted := filepath.Join(root, StorageDeletedRootDir)
	writeAgedFile(t, filepath.Join(root, "elsewhere.txt"), deletedRetentionTestNow)
	if err := os.MkdirAll(deleted, 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "elsewhere.txt"), filepath.Join(deleted, deletedStorageRetentionStartFile)); err != nil {
		t.Fatal(err)
	}
	if _, err := PruneExpiredDeletedStorage(deletedRetentionTestNow); err == nil {
		t.Fatal("a linked retention start must stop the sweep")
	}
}

// The retention sweep may remove a stale, empty archive folder just as the mover
// installs a file into it. The mover recreates the folder and tries once more,
// so the deleted row's files never stay behind in active storage.
func TestMovePathToDeletedStorageRecreatesAnArchiveFolderRemovedMeanwhile(t *testing.T) {
	withWorkingDirectory(t)
	useStorageArchiveClock(t, deletedRetentionTestNow)
	source := filepath.Join(StorageRootDir, "104", "41", "original", "photo.jpg")
	writeAgedFile(t, source, deletedRetentionTestNow.Add(-1000*24*time.Hour))
	// An empty archive folder from an earlier deletion: the move merges into it.
	archivedFolder := filepath.Join(StorageDeletedRootDir, "104", "41", "original")
	if err := os.MkdirAll(archivedFolder, 0750); err != nil {
		t.Fatal(err)
	}
	original := storagePathRename
	removed := false
	storagePathRename = func(oldPath, newPath string) error {
		if !removed {
			removed = true
			// What a concurrent sweep does between the mover's checks and its rename.
			if err := os.Remove(filepath.Dir(newPath)); err != nil {
				t.Fatal(err)
			}
		}
		return original(oldPath, newPath)
	}
	t.Cleanup(func() { storagePathRename = original })

	if err := MovePathToDeletedStorage(
		filepath.Join(StorageRootDir, "104", "41"),
		filepath.Join(StorageDeletedRootDir, "104", "41"),
	); err != nil {
		t.Fatal(err)
	}
	if !removed {
		t.Fatal("the test hook did not run")
	}
	assertExists(t, source, false)
	assertModifiedAt(t, filepath.Join(archivedFolder, "photo.jpg"), deletedRetentionTestNow)
}

// A sweep running while the mover installs a file must never see the file's
// upload time in the archive: the file carries its archival time already when
// it arrives (Codex plan check P1, 7.12.2026).
func TestMovedFilesArriveInTheArchiveAlreadyStamped(t *testing.T) {
	for _, crossFilesystem := range []bool{false, true} {
		t.Run(map[bool]string{false: "rename", true: "copy"}[crossFilesystem], func(t *testing.T) {
			withWorkingDirectory(t)
			if crossFilesystem {
				forceCrossFilesystemRename(t)
			}
			useStorageArchiveClock(t, deletedRetentionTestNow)
			uploaded := deletedRetentionTestNow.Add(-1000 * 24 * time.Hour)
			writeAgedFile(t, filepath.Join(StorageRootDir, "104", "41", "original", "photo.jpg"), uploaded)
			installed := filepath.Join(StorageDeletedRootDir, "104", "41", "original", "photo.jpg")
			var seenAtInstall time.Time
			original := storageArchiveInstallRename
			storageArchiveInstallRename = func(oldPath, newPath string) error {
				if err := original(oldPath, newPath); err != nil {
					return err
				}
				if info, err := os.Stat(installed); err == nil {
					seenAtInstall = info.ModTime()
				}
				return nil
			}
			t.Cleanup(func() { storageArchiveInstallRename = original })
			originalRename := storagePathRename
			storagePathRename = func(oldPath, newPath string) error {
				if err := originalRename(oldPath, newPath); err != nil {
					return err
				}
				if info, err := os.Stat(installed); err == nil {
					seenAtInstall = info.ModTime()
				}
				return nil
			}
			t.Cleanup(func() { storagePathRename = originalRename })

			if err := MovePathToDeletedStorage(
				filepath.Join(StorageRootDir, "104", "41"),
				filepath.Join(StorageDeletedRootDir, "104", "41"),
			); err != nil {
				t.Fatal(err)
			}
			if !seenAtInstall.Equal(deletedRetentionTestNow) {
				t.Fatalf("file entered the archive with time %s, want %s", seenAtInstall.UTC(), deletedRetentionTestNow)
			}
		})
	}
}

// Only folders named by a dataset number are read; a file with such a name at
// the archive root is not an archive entry (Codex plan check P2, 7.12.2026).
func TestPruneExpiredDeletedStorageLeavesNumberedRootFiles(t *testing.T) {
	root := withWorkingDirectory(t)
	now := time.Now().UTC().Truncate(time.Second)
	deleted := filepath.Join(root, StorageDeletedRootDir)
	if err := os.MkdirAll(deleted, 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(deleted, deletedStorageRetentionStartFile), []byte(now.Add(-400*24*time.Hour).Format(time.RFC3339Nano)), 0640); err != nil {
		t.Fatal(err)
	}
	numbered := filepath.Join(deleted, "123")
	writeAgedFile(t, numbered, now.Add(-1000*24*time.Hour))
	result, err := PruneExpiredDeletedStorage(now)
	if err != nil {
		t.Fatal(err)
	}
	assertExists(t, numbered, true)
	if result.RemovedFiles != 0 || result.SkippedEntries != 1 {
		t.Fatalf("unexpected counts: %+v", result)
	}
}

// A file this process may rename but not re-time (another owner's file in a
// writable folder) must not enter the archive with its upload time: it is
// copied instead, and the copy is stamped before it is installed (Codex
// review round 1, P1, 7.12.2026).
func TestUnstampableFilesAreCopiedIntoTheArchiveStamped(t *testing.T) {
	withWorkingDirectory(t)
	useStorageArchiveClock(t, deletedRetentionTestNow)
	source := filepath.Join(StorageRootDir, "104", "41", "original", "photo.jpg")
	writeAgedFile(t, source, deletedRetentionTestNow.Add(-1000*24*time.Hour))
	sourceRoot, err := filepath.Abs(StorageRootDir)
	if err != nil {
		t.Fatal(err)
	}
	original := storageArchiveChtimes
	storageArchiveChtimes = func(path string, atime, mtime time.Time) error {
		if rel, err := filepath.Rel(sourceRoot, path); err == nil && !strings.HasPrefix(rel, "..") {
			return os.ErrPermission
		}
		return original(path, atime, mtime)
	}
	t.Cleanup(func() { storageArchiveChtimes = original })
	renamed := false
	originalRename := storagePathRename
	storagePathRename = func(oldPath, newPath string) error {
		renamed = true
		return originalRename(oldPath, newPath)
	}
	t.Cleanup(func() { storagePathRename = originalRename })

	if err := MovePathToDeletedStorage(
		filepath.Join(StorageRootDir, "104", "41"),
		filepath.Join(StorageDeletedRootDir, "104", "41"),
	); err != nil {
		t.Fatal(err)
	}
	if renamed {
		t.Fatal("an unstampable file was renamed into the archive with its upload time")
	}
	assertExists(t, source, false)
	assertModifiedAt(t, filepath.Join(StorageDeletedRootDir, "104", "41", "original", "photo.jpg"), deletedRetentionTestNow)
}
