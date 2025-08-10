package utils

import (
	"crypto/rand"
	"fmt"
	randMath "math/rand"
	"strconv"
	"strings"
	"time"
)

func GenerateRandomString(length int) string {
	const letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	bytes := make([]byte, length)
	rand.Read(bytes)
	for i, b := range bytes {
		bytes[i] = letters[b%byte(len(letters))]
	}
	return string(bytes)
}
func generateRandomCountryCode() string {
	// 定义可能的国家地区代码列表
	countryCodes := []string{"US", "CA", "UK", "DE", "FR", "JP", "CN", "IN", "BR", "AU", "HK", "TW", "SG", "KH", "GH", "GU", "IR", "IL", "LA", "MO", "MX", "MX", "MM", "SO"}

	// 设置随机数种子
	randMath.Seed(time.Now().UnixNano())

	// 从列表中随机选择一个国家地区代码
	randomIndex := randMath.Intn(len(countryCodes))
	randomCountryCode := countryCodes[randomIndex]

	return strings.ToLower(randomCountryCode)
}
func generateRandomNumber(max int) int {
	randMath.Seed(time.Now().UnixNano())
	return randMath.Intn(max)
}
func generateRandomNodeName() string {
	ret := generateRandomCountryCode() +
		"-dc-" +
		strconv.Itoa(generateRandomNumber(4)+1) +
		"-node-" +
		strconv.Itoa(generateRandomNumber(56)+1)
	return ret
}
func generatePrivateIP() string {
	randMath.Seed(time.Now().UnixNano())
	r := randMath.Intn(3)

	switch r {
	case 0:
		// Generate a random 10.x.x.x IP address
		return fmt.Sprintf("10.%d.%d.%d", randMath.Intn(256), randMath.Intn(256), randMath.Intn(256))
	case 1:
		// Generate a random 172.[16-31].x.x IP address
		return fmt.Sprintf("172.%d.%d.%d", randMath.Intn(16)+16, randMath.Intn(256), randMath.Intn(256))
	default:
		// Generate a random 192.168.x.x IP address
		return fmt.Sprintf("192.168.%d.%d", randMath.Intn(256), randMath.Intn(256))
	}
}
func GenerateRandomNode() string {
	return generateRandomNodeName() + "(" + generatePrivateIP() + ")"
}
func GenerateRandomBytes(length int) ([]byte, error) {
	randomBytes := make([]byte, length)
	_, err := rand.Read(randomBytes)
	if err != nil {
		return nil, err
	}
	return randomBytes, nil
}
