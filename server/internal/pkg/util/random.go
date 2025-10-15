package util

import (
	"crypto/rand"
	"encoding/hex"
)

// GenerateInviteCode 生成32位邀请码
func GenerateInviteCode() string {
	return GenerateRandomString(32)
}

// GenerateRandomString 生成指定长度的随机字符串
func GenerateRandomString(length int) string {
	// 生成随机字节
	bytes := make([]byte, length/2)
	if _, err := rand.Read(bytes); err != nil {
		// 如果生成失败，使用时间戳作为后备方案
		return hex.EncodeToString([]byte(GetCurrentTime().String()))[:length]
	}

	return hex.EncodeToString(bytes)
}
