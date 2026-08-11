package cache

import (
	"crypto/sha256"
	"fmt"
	"io/ioutil"
)

// GenerateCacheKey creates a unique key based on file content to ensure cache invalidation.
func GenerateCacheKey(filePath string) (string, error) {
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(content)
	return fmt.Sprintf("%s-%x", filePath, hash), nil
}