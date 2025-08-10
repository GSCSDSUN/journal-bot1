package crypto

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
)

func DerivedKey(uid string, slat string, seed int64, password string) [32]byte {
	random := rand.New(rand.NewSource(seed))
	rawKeyLen := len(password + uid + slat)
	obfKey := make([]byte, rawKeyLen)
	obfKey = copySlice(obfKey, []byte(uid), random.Intn(rawKeyLen))
	random = rand.New(rand.NewSource(seed + seed))
	obfKey = copySlice(obfKey, []byte(slat), random.Intn(rawKeyLen))
	random = rand.New(rand.NewSource(seed + seed + seed))
	obfKey = copySlice(obfKey, []byte(password), random.Intn(rawKeyLen))
	return sha256.Sum256(obfKey)
}
func copySlice(src []byte, data []byte, dst int) (newValues []byte) {
	newValues = src
	if dst+len(data) <= len(newValues) {
		copy(src[dst:], data) // 使用 copy 函數賦值
	} else {
		fmt.Println("錯誤：賦值範圍超出切片長度")
		return
	}
	return
}
