package utils

import (
	"crypto/sha256"
	"fmt"
)

func SHA256ToString(data []byte) (result string) {
	sum := sha256.Sum256(data)
	result = fmt.Sprintf("%x", sum)
	return result
}
