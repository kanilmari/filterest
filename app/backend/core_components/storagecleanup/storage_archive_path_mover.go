// storage_archive_path_mover.go
// Moves media from active storage into the recoverable deleted-media archive.
// Bridges ordinary same-filesystem renames and safe cross-filesystem copy fallback.
// Exists so committed row and dataset deletions retain every recoverable file.
package storagecleanup

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"easelect/backend/core_components/runtimepaths"
)

var storagePathRename = renameStoragePathNoReplace
var storageArchiveInstallRename = renameStoragePathNoReplace
var storageRegularFileCopier = copyStorageRegularFile

// storageArchiveClock gives each move its archival time; tests replace it.
var storageArchiveClock = func() time.Time { return time.Now().UTC() }

// MovePathToDeletedStorage moves one file or directory from storage/ to storage_deleted/.
// Existing directories are merged; other name clashes keep both entries. Both
// trees are checked before any move, and cross-filesystem copies are durable
// before their sources are removed. A partial merge can safely be retried.
func MovePathToDeletedStorage(sourcePath, destinationPath string) error {
	roots := runtimepaths.Current()
	sourceRelativePath, err := storageRelativePath(roots.StorageRoot, sourcePath, "source")
	if err != nil {
		return err
	}
	destinationRelativePath, err := storageRelativePath(
		roots.StorageDeletedRoot,
		destinationPath,
		"destination",
	)
	if err != nil {
		return err
	}
	sourceRoot, err := resolveStorageRootDirectory(roots.StorageRoot, false)
	if err != nil {
		return err
	}
	destinationRoot, err := resolveStorageRootDirectory(roots.StorageDeletedRoot, true)
	if err != nil {
		return err
	}
	resolvedSourcePath := filepath.Join(sourceRoot, sourceRelativePath)
	resolvedDestinationPath := filepath.Join(destinationRoot, destinationRelativePath)
	if storagePathsOverlap(resolvedSourcePath, resolvedDestinationPath) {
		return fmt.Errorf("storage source and destination overlap: %s -> %s", sourcePath, destinationPath)
	}

	if err := rejectStoragePathSymlinks(sourceRoot, resolvedSourcePath); err != nil {
		return err
	}

	sourceInfo, err := os.Lstat(resolvedSourcePath)
	if err != nil {
		return fmt.Errorf("inspect storage source %s: %w", sourcePath, err)
	}
	// Check complete trees up front: finding an unsafe later sibling must not
	// leave an otherwise ordinary delete partly archived.
	if err := validateStorageArchiveTree(resolvedSourcePath); err != nil {
		return err
	}
	if err := rejectStoragePathSymlinks(destinationRoot, resolvedDestinationPath); err != nil {
		return err
	}
	if _, destinationErr := os.Lstat(resolvedDestinationPath); destinationErr == nil {
		if err := validateStorageArchiveTree(resolvedDestinationPath); err != nil {
			return err
		}
	} else if !os.IsNotExist(destinationErr) {
		return fmt.Errorf("inspect deleted-storage destination %s: %w", destinationPath, destinationErr)
	}

	destinationParent := filepath.Dir(resolvedDestinationPath)
	if err := ensureStorageDirectoryComponents(destinationRoot, destinationParent, 0755); err != nil {
		return fmt.Errorf("create deleted-storage destination parent %s: %w", destinationParent, err)
	}
	archivedAt := storageArchiveClock()
	err = moveStorageArchiveEntry(resolvedSourcePath, resolvedDestinationPath, sourceInfo, archivedAt)
	if err == nil || !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	// The daily retention sweep removes archive folders that stayed empty, so one
	// may vanish between the checks above and the install. Recreate the checked
	// parents and try once more: an interrupted merge is safe to repeat, and the
	// files must not stay behind in active storage.
	retryInfo, statErr := os.Lstat(resolvedSourcePath)
	if statErr != nil {
		return err
	}
	if ensureErr := ensureStorageDirectoryComponents(destinationRoot, destinationParent, 0755); ensureErr != nil {
		return err
	}
	return moveStorageArchiveEntry(resolvedSourcePath, resolvedDestinationPath, retryInfo, archivedAt)
}

func storagePathsOverlap(sourcePath, destinationPath string) bool {
	for _, pair := range [][2]string{{sourcePath, destinationPath}, {destinationPath, sourcePath}} {
		relative, err := filepath.Rel(pair[0], pair[1])
		if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// validateStorageArchiveTree refuses links and special files even on the
// same-filesystem rename path, which otherwise never inspects descendants.
func validateStorageArchiveTree(path string) error {
	return filepath.WalkDir(path, func(entryPath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("inspect storage archive path %s: %w", entryPath, walkErr)
		}
		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("inspect storage archive entry %s: %w", entryPath, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("storage archive refuses symbolic link: %s", entryPath)
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return fmt.Errorf("storage archive refuses non-regular file: %s", entryPath)
		}
		return nil
	})
}

func moveStorageArchiveEntry(sourcePath, destinationPath string, sourceInfo fs.FileInfo, archivedAt time.Time) error {
	destinationInfo, err := os.Lstat(destinationPath)
	if err == nil {
		if err := validateStorageArchiveTree(destinationPath); err != nil {
			return err
		}
		if sourceInfo.IsDir() && destinationInfo.IsDir() {
			return mergeStorageArchiveDirectory(sourcePath, destinationPath, archivedAt)
		}
		destinationPath, err = storageArchiveClashPath(destinationPath, sourceInfo.IsDir(), archivedAt)
		if err != nil {
			return fmt.Errorf("choose archive name for remaining source %s: %w", sourcePath, err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect archive destination for remaining source %s: %w", sourcePath, err)
	}

	// The archive keeps each file for 90 days from its archival time (K112). A
	// rename keeps the upload time, so the files are stamped before they enter
	// the archive: a retention sweep running meanwhile must never see the old
	// time there. Files are about to leave active storage, so the early stamp
	// changes nothing that is still served. A file this process may move but
	// not re-time (another owner's) is copied instead: the copy is ours, and it
	// is stamped before it is installed.
	if err := stampStorageArchiveFiles(sourcePath, archivedAt); err != nil {
		if err := copyStoragePathThenRemoveSource(sourcePath, destinationPath, sourceInfo, archivedAt); err != nil {
			return fmt.Errorf("copy unstampable storage path %s -> %s: %w", sourcePath, destinationPath, err)
		}
	} else if err := storagePathRename(sourcePath, destinationPath); err != nil {
		if !errors.Is(err, syscall.EXDEV) {
			return fmt.Errorf("move remaining storage path %s -> %s: %w", sourcePath, destinationPath, err)
		}
		if err := copyStoragePathThenRemoveSource(sourcePath, destinationPath, sourceInfo, archivedAt); err != nil {
			return fmt.Errorf("copy cross-filesystem storage path %s -> %s: %w", sourcePath, destinationPath, err)
		}
	}
	// Only what this call installed is stamped; files an earlier deletion
	// archived in the same folder keep their own time.
	if err := stampStorageArchiveFiles(destinationPath, archivedAt); err != nil {
		return fmt.Errorf("record archival time of %s: %w", destinationPath, err)
	}
	return nil
}

// mergeStorageArchiveDirectory moves sorted entries independently. It never
// removes a source directory recursively: only an empty one may be removed,
// so a later failure leaves all unarchived content at the named source path.
func mergeStorageArchiveDirectory(sourcePath, destinationPath string, archivedAt time.Time) error {
	entries, err := os.ReadDir(sourcePath)
	if err != nil {
		return fmt.Errorf("read remaining storage directory %s: %w", sourcePath, err)
	}
	for _, entry := range entries {
		sourceEntry := filepath.Join(sourcePath, entry.Name())
		info, err := os.Lstat(sourceEntry)
		if err != nil {
			return fmt.Errorf("inspect remaining storage path %s: %w", sourceEntry, err)
		}
		if err := validateStorageArchiveTree(sourceEntry); err != nil {
			return err
		}
		if err := moveStorageArchiveEntry(sourceEntry, filepath.Join(destinationPath, entry.Name()), info, archivedAt); err != nil {
			return err
		}
	}
	if err := os.Remove(sourcePath); err != nil {
		return fmt.Errorf("remove emptied storage directory %s: %w", sourcePath, err)
	}
	return nil
}

// storageArchiveClashPath keeps file extensions and uses one UTC timestamp per
// operation plus the first free counter. Installation still uses no-replace
// rename, so a concurrent arrival cannot overwrite either recovery copy.
func storageArchiveClashPath(destinationPath string, directory bool, archivedAt time.Time) (string, error) {
	extension := ""
	if !directory {
		extension = filepath.Ext(destinationPath)
	}
	stem := strings.TrimSuffix(destinationPath, extension)
	for counter := 1; ; counter++ {
		candidate := fmt.Sprintf("%s.deleted-%s-%d%s", stem, archivedAt.UTC().Format("20060102T150405.000000000Z"), counter, extension)
		if _, err := os.Lstat(candidate); os.IsNotExist(err) {
			return candidate, nil
		} else if err != nil {
			return "", err
		} else if err := validateStorageArchiveTree(candidate); err != nil {
			return "", err
		}
	}
}

func storageRelativePath(rootPath, candidatePath, label string) (string, error) {
	rootAbsolute, err := filepath.Abs(rootPath)
	if err != nil {
		return "", fmt.Errorf("resolve %s storage root: %w", label, err)
	}
	candidateAbsolute, err := filepath.Abs(candidatePath)
	if err != nil {
		return "", fmt.Errorf("resolve %s storage path: %w", label, err)
	}
	relativePath, err := filepath.Rel(rootAbsolute, candidateAbsolute)
	if err != nil {
		return "", fmt.Errorf("compare %s storage path: %w", label, err)
	}
	if relativePath == "." || relativePath == ".." || strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s storage path escapes its root: %s", label, candidatePath)
	}
	return relativePath, nil
}

func resolveStorageRootDirectory(rootPath string, create bool) (string, error) {
	rootInfo, err := os.Lstat(rootPath)
	if os.IsNotExist(err) && create {
		if mkdirErr := os.MkdirAll(rootPath, 0755); mkdirErr != nil {
			return "", fmt.Errorf("create storage root %s: %w", rootPath, mkdirErr)
		}
		rootInfo, err = os.Lstat(rootPath)
	}
	if err != nil {
		return "", fmt.Errorf("inspect storage root %s: %w", rootPath, err)
	}
	if rootInfo.Mode()&os.ModeSymlink == 0 && !rootInfo.IsDir() {
		return "", fmt.Errorf("storage root must be a directory or a directory symlink: %s", rootPath)
	}
	resolvedRoot, err := filepath.EvalSymlinks(rootPath)
	if err != nil {
		return "", fmt.Errorf("resolve storage root symlink %s: %w", rootPath, err)
	}
	resolvedRoot, err = filepath.Abs(resolvedRoot)
	if err != nil {
		return "", fmt.Errorf("resolve absolute storage root %s: %w", rootPath, err)
	}
	resolvedInfo, err := os.Stat(resolvedRoot)
	if err != nil {
		return "", fmt.Errorf("inspect resolved storage root %s: %w", resolvedRoot, err)
	}
	if !resolvedInfo.IsDir() {
		return "", fmt.Errorf("resolved storage root is not a directory: %s", resolvedRoot)
	}
	return resolvedRoot, nil
}

func ensureStorageDirectoryComponents(rootPath, directoryPath string, mode fs.FileMode) error {
	relativePath, err := filepath.Rel(rootPath, directoryPath)
	if err != nil {
		return err
	}
	if relativePath == ".." || strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) {
		return fmt.Errorf("storage directory escapes its root: %s", directoryPath)
	}
	if relativePath == "." {
		return nil
	}

	currentPath := rootPath
	for _, pathPart := range strings.Split(relativePath, string(filepath.Separator)) {
		currentPath = filepath.Join(currentPath, pathPart)
		pathInfo, pathErr := os.Lstat(currentPath)
		if os.IsNotExist(pathErr) {
			if mkdirErr := os.Mkdir(currentPath, mode); mkdirErr != nil {
				return mkdirErr
			}
			pathInfo, pathErr = os.Lstat(currentPath)
		}
		if pathErr != nil {
			return pathErr
		}
		if pathInfo.Mode()&os.ModeSymlink != 0 || !pathInfo.IsDir() {
			return fmt.Errorf("storage directory component must be a real directory: %s", currentPath)
		}
	}
	return nil
}

func rejectStoragePathSymlinks(rootPath, candidatePath string) error {
	rootAbsolute, err := filepath.Abs(rootPath)
	if err != nil {
		return err
	}
	candidateAbsolute, err := filepath.Abs(candidatePath)
	if err != nil {
		return err
	}
	relativePath, err := filepath.Rel(rootAbsolute, candidateAbsolute)
	if err != nil {
		return err
	}

	currentPath := rootAbsolute
	for _, pathPart := range strings.Split(relativePath, string(filepath.Separator)) {
		currentPath = filepath.Join(currentPath, pathPart)
		pathInfo, pathErr := os.Lstat(currentPath)
		if os.IsNotExist(pathErr) {
			return nil
		}
		if pathErr != nil {
			return fmt.Errorf("inspect storage path component %s: %w", currentPath, pathErr)
		}
		if pathInfo.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("storage path must not cross a symbolic link: %s", currentPath)
		}
	}
	return nil
}

func copyStoragePathThenRemoveSource(sourcePath, destinationPath string, sourceInfo fs.FileInfo, archivedAt time.Time) error {
	if _, err := os.Lstat(destinationPath); err == nil {
		return fmt.Errorf("destination already exists: %s", destinationPath)
	} else if !os.IsNotExist(err) {
		return err
	}

	destinationParent := filepath.Dir(destinationPath)
	temporaryPath := ""
	if sourceInfo.IsDir() {
		temporaryDirectory, err := os.MkdirTemp(destinationParent, "."+filepath.Base(destinationPath)+".archive-")
		if err != nil {
			return err
		}
		temporaryPath = temporaryDirectory
		if err := os.Chmod(temporaryPath, sourceInfo.Mode().Perm()); err != nil {
			_ = os.RemoveAll(temporaryPath)
			return err
		}
		if err := copyStorageDirectoryContents(sourcePath, temporaryPath); err != nil {
			_ = os.RemoveAll(temporaryPath)
			return err
		}
		if err := syncStorageDirectory(temporaryPath); err != nil {
			_ = os.RemoveAll(temporaryPath)
			return err
		}
	} else if sourceInfo.Mode().IsRegular() {
		temporaryFile, err := os.CreateTemp(destinationParent, "."+filepath.Base(destinationPath)+".archive-")
		if err != nil {
			return err
		}
		temporaryPath = temporaryFile.Name()
		if err := temporaryFile.Close(); err != nil {
			_ = os.Remove(temporaryPath)
			return err
		}
		if err := storageRegularFileCopier(sourcePath, temporaryPath, sourceInfo); err != nil {
			_ = os.Remove(temporaryPath)
			return err
		}
	} else {
		return fmt.Errorf("unsupported storage file type: %s", sourcePath)
	}

	// A copy has the copy's time; it carries the archival time into the archive.
	if err := stampStorageArchiveFiles(temporaryPath, archivedAt); err != nil {
		_ = os.RemoveAll(temporaryPath)
		return err
	}
	if err := storageArchiveInstallRename(temporaryPath, destinationPath); err != nil {
		_ = os.RemoveAll(temporaryPath)
		return err
	}
	if err := syncStorageDirectory(destinationParent); err != nil {
		return err
	}

	if sourceInfo.IsDir() {
		if err := os.RemoveAll(sourcePath); err != nil {
			return err
		}
		return nil
	}
	return os.Remove(sourcePath)
}

func copyStorageDirectoryContents(sourceDirectory, destinationDirectory string) error {
	entries, err := os.ReadDir(sourceDirectory)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		sourcePath := filepath.Join(sourceDirectory, entry.Name())
		destinationPath := filepath.Join(destinationDirectory, entry.Name())
		sourceInfo, err := os.Lstat(sourcePath)
		if err != nil {
			return err
		}
		if sourceInfo.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("storage archive copy refuses symbolic link: %s", sourcePath)
		}
		if sourceInfo.IsDir() {
			if err := os.Mkdir(destinationPath, sourceInfo.Mode().Perm()); err != nil {
				return err
			}
			if err := copyStorageDirectoryContents(sourcePath, destinationPath); err != nil {
				return err
			}
			if err := syncStorageDirectory(destinationPath); err != nil {
				return err
			}
			continue
		}
		if !sourceInfo.Mode().IsRegular() {
			return fmt.Errorf("storage archive copy refuses non-regular file: %s", sourcePath)
		}
		if err := storageRegularFileCopier(sourcePath, destinationPath, sourceInfo); err != nil {
			return fmt.Errorf("copy remaining storage file %s: %w", sourcePath, err)
		}
	}
	return nil
}

func copyStorageRegularFile(sourcePath, destinationPath string, sourceInfo fs.FileInfo) error {
	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	openedInfo, err := sourceFile.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(sourceInfo, openedInfo) {
		return fmt.Errorf("storage source changed while opening: %s", sourcePath)
	}

	destinationFile, err := os.OpenFile(
		destinationPath,
		os.O_CREATE|os.O_WRONLY|os.O_TRUNC,
		sourceInfo.Mode().Perm(),
	)
	if err != nil {
		return err
	}
	// CreateTemp starts at 0600; OpenFile's mode does not change an existing
	// staging file. Preserve the incoming permissions before syncing it.
	if err := destinationFile.Chmod(sourceInfo.Mode().Perm()); err != nil {
		_ = destinationFile.Close()
		return err
	}
	copiedBytes, copyErr := io.Copy(destinationFile, sourceFile)
	if copyErr == nil && copiedBytes != openedInfo.Size() {
		copyErr = fmt.Errorf("copied %d bytes, expected %d", copiedBytes, openedInfo.Size())
	}
	if copyErr == nil {
		copyErr = destinationFile.Sync()
	}
	closeErr := destinationFile.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func syncStorageDirectory(directoryPath string) error {
	directory, err := os.Open(directoryPath)
	if err != nil {
		return err
	}
	defer directory.Close()
	if err := directory.Sync(); err != nil &&
		!errors.Is(err, syscall.EINVAL) &&
		!errors.Is(err, syscall.ENOTSUP) {
		return err
	}
	return nil
}
