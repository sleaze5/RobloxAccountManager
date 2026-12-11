package appdata

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// MoveError is shown to the user as is.
type MoveError struct {
	Message string
	Err     error
}

func (err *MoveError) Error() string { return err.Message }

func (err *MoveError) Unwrap() error { return err.Err }

const notMoved = "Could not move the data. It stays in the current folder."

func moveError(message string, err error) error {
	return &MoveError{Message: message, Err: err}
}

func CheckMove(target Mode) error {
	_, _, err := moveRoots(target)
	return err
}

// Move must run before anything opens files in either root. An error with
// moved set means only the old copy could not be removed.
func Move(target Mode) (moved bool, err error) {
	source, destination, err := moveRoots(target)
	if err != nil {
		return false, err
	}
	if err := copyStorage(source, destination); err != nil {
		return false, err
	}
	if err := removeStorage(source); err != nil {
		return true, moveError("The data moved, but the app could not delete the old copy. Delete it so the app stops asking which data to use.", err)
	}
	return true, nil
}

func moveRoots(target Mode) (Paths, Paths, error) {
	if _, err := parseMode(string(target)); err != nil {
		return Paths{}, Paths{}, moveError("This storage option is unavailable.", err)
	}
	executableDirectory, err := resolveExecutableDirectory()
	if err != nil {
		return Paths{}, Paths{}, moveError("Could not find the app folder.", err)
	}
	portable, standard, err := candidateDirectories(executableDirectory)
	if err != nil || portable == "" {
		return Paths{}, Paths{}, moveError("This storage option is unavailable.", err)
	}
	sourceRoot, destinationRoot := standard, portable
	if target == ModeStandard {
		sourceRoot, destinationRoot = portable, standard
	}
	if state, err := inspectRoot(sourceRoot); err != nil || state != RootVault {
		return Paths{}, Paths{}, moveError("The app can move only a complete vault.", err)
	}
	destination, err := At(destinationRoot)
	if err != nil {
		return Paths{}, Paths{}, moveError("The storage folder cannot be on a network drive.", err)
	}
	if state, err := inspectRoot(destinationRoot); err != nil || hasVaultData(state) || hasEntries(destination.VaultRoot) {
		return Paths{}, Paths{}, moveError("The other folder already has vault files. Move or delete them first.", err)
	}
	return layout(sourceRoot), destination, nil
}

// Staging means an interrupted move never leaves a partial vault.
func copyStorage(source, destination Paths) error {
	storageRoot := filepath.Dir(destination.VaultRoot)
	if err := PreparePrivateDirectory(storageRoot); err != nil {
		return moveError("Could not create the storage folder.", err)
	}
	staging, err := os.MkdirTemp(storageRoot, ".move-")
	if err != nil {
		return moveError("Could not create the storage folder.", err)
	}
	defer func() { _ = os.RemoveAll(staging) }()
	if err := restrictDirectory(staging); err != nil {
		return moveError("Could not create the storage folder.", err)
	}
	if err := stageAndPublishStorage(staging, source, destination); err != nil {
		return moveError(notMoved, err)
	}
	return nil
}

func stageAndPublishStorage(staging string, source, destination Paths) error {
	stagedSettings := filepath.Join(staging, filepath.Base(source.Settings))
	stagedVault := filepath.Join(staging, filepath.Base(source.VaultRoot))
	stagedBackups := filepath.Join(staging, filepath.Base(source.BackupsRoot))
	if err := copyVerified(source.VaultRoot, stagedVault); err != nil {
		return err
	}
	if !regularFile(filepath.Join(stagedVault, filepath.Base(source.Vault))) ||
		!regularFile(filepath.Join(stagedVault, filepath.Base(source.VaultKey))) {
		return errors.New("incomplete staged vault")
	}
	hasSettings, err := copyOptional(source.Settings, stagedSettings)
	if err != nil {
		return err
	}
	if hasSettings && !regularFile(stagedSettings) {
		return errors.New("invalid staged settings file")
	}
	hasBackups, err := copyOptional(source.BackupsRoot, stagedBackups)
	if err != nil {
		return err
	}
	// The vault goes into place last. Until then, the target has no vault files,
	// so a crash leaves the vault in use in the source root.
	if hasBackups {
		if err := commitBackups(stagedBackups, destination.BackupsRoot); err != nil {
			return err
		}
	}
	if hasSettings {
		if err := ReplaceFile(stagedSettings, destination.Settings); err != nil {
			return err
		}
	}
	if err := os.Remove(destination.VaultRoot); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove empty destination vault: %w", err)
	}
	if err := os.Rename(stagedVault, destination.VaultRoot); err != nil {
		return fmt.Errorf("publish staged vault: %w", err)
	}
	return nil
}

func commitBackups(staged, destination string) error {
	entries, err := os.ReadDir(staged)
	if err != nil {
		return fmt.Errorf("read staged backups: %w", err)
	}
	if status, err := os.Lstat(destination); err == nil {
		if !status.IsDir() {
			return errors.New("the backup destination is not a directory")
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("inspect backup destination: %w", err)
	}
	if err := PreparePrivateDirectory(destination); err != nil {
		return err
	}
	for _, entry := range entries {
		target := filepath.Join(destination, entry.Name())
		source := filepath.Join(staged, entry.Name())
		if _, err := os.Lstat(target); err == nil {
			// A previous move may have published this backup before it stopped.
			if err := verifyExistingBackup(source, target); err != nil {
				return err
			}
			continue
		} else if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("inspect existing backup: %w", err)
		}
		if err := os.Rename(source, target); err != nil {
			return fmt.Errorf("publish staged backup: %w", err)
		}
	}
	return nil
}

func verifyExistingBackup(source, destination string) error {
	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return fmt.Errorf("resolve staged backup path: %w", err)
		}
		target := filepath.Join(destination, relative)
		status, err := os.Lstat(target)
		if err != nil {
			return fmt.Errorf("inspect existing backup entry: %w", err)
		}
		if status.Mode().Type() != entry.Type() {
			return errors.New("backup entry types differ")
		}
		if entry.IsDir() {
			return nil
		}
		expected, err := fileHash(path)
		if err != nil {
			return err
		}
		return verifyFileHash(target, expected)
	})
	if err != nil {
		return fmt.Errorf("verify existing backup: %w", err)
	}
	return nil
}

// The vault goes first, so a later failure never leaves a vault in both roots.
func removeStorage(source Paths) error {
	if err := os.RemoveAll(source.VaultRoot); err != nil {
		return fmt.Errorf("remove source vault: %w", err)
	}
	var err error
	for _, path := range []string{source.Settings, source.BackupsRoot, filepath.Dir(source.CfTRuntimeRoot), filepath.Dir(source.CfTInstallRoot)} {
		err = errors.Join(err, os.RemoveAll(path))
	}
	_ = os.Remove(filepath.Dir(source.VaultRoot))
	return err
}

// Only the top-level settings file and backup folder may be absent.
func copyOptional(source, destination string) (bool, error) {
	_, err := os.Lstat(source)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect optional source: %w", err)
	}
	if err := copyVerified(source, destination); err != nil {
		return false, err
	}
	return true, nil
}

func copyVerified(source, destination string) error {
	sourceStatus, err := os.Lstat(source)
	if err != nil {
		return fmt.Errorf("inspect source path: %w", err)
	}
	switch {
	case sourceStatus.IsDir():
		if err := os.Mkdir(destination, 0o700); err != nil {
			return fmt.Errorf("create destination directory: %w", err)
		}
		if err := restrictDirectory(destination); err != nil {
			return err
		}
		entries, err := os.ReadDir(source)
		if err != nil {
			return fmt.Errorf("read source directory: %w", err)
		}
		for _, entry := range entries {
			if err := copyVerified(filepath.Join(source, entry.Name()), filepath.Join(destination, entry.Name())); err != nil {
				return err
			}
		}
		return nil
	case sourceStatus.Mode().IsRegular():
		return copyFile(source, destination)
	default:
		return fmt.Errorf("%q is not a regular file", filepath.Base(source))
	}
}

func copyFile(source, destination string) error {
	input, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("open source file: %w", err)
	}
	defer func() { _ = input.Close() }()
	output, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create destination file: %w", err)
	}
	expected := sha256.New()
	_, copyError := io.Copy(output, io.TeeReader(input, expected))
	syncError := output.Sync()
	closeError := output.Close()
	if err := errors.Join(copyError, syncError, closeError); err != nil {
		return fmt.Errorf("copy %q: %w", filepath.Base(source), err)
	}
	if err := RestrictFile(destination); err != nil {
		return err
	}
	return verifyFileHash(destination, expected.Sum(nil))
}

func verifyFileHash(destination string, expected []byte) error {
	actual, err := fileHash(destination)
	if err != nil {
		return err
	}
	if !bytes.Equal(actual, expected) {
		return fmt.Errorf("copy of %q does not match", filepath.Base(destination))
	}
	return nil
}

func fileHash(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open file to hash: %w", err)
	}
	defer func() { _ = file.Close() }()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return nil, fmt.Errorf("hash file: %w", err)
	}
	return hash.Sum(nil), nil
}
