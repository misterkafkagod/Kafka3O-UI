package route

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
)

// HashStaticFiles returns the first 16 hex digits of the SHA-256 of every file in files, keyed by its path.
func HashStaticFiles(files fs.FS) map[string]string {
	hashes := map[string]string{}
	_ = fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		hashes[path] = hex.EncodeToString(sum[:])[:16]
		return nil
	})
	return hashes
}
