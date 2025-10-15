package validator

import (
	"errors"
	"regexp"
	"unicode"
)

var (
	// 中国大陆手机号正则：1开头的11位数字
	phoneRegex = regexp.MustCompile(`^1[3-9]\d{9}$`)
)

// ValidatePhone 验证手机号格式
func ValidatePhone(phone string) error {
	if phone == "" {
		return errors.New("手机号不能为空")
	}

	if !phoneRegex.MatchString(phone) {
		return errors.New("手机号格式不正确，请输入11位中国大陆手机号")
	}

	return nil
}

// ValidatePassword 验证密码强度
func ValidatePassword(password string) error {
	if password == "" {
		return errors.New("密码不能为空")
	}

	// 长度检查
	if len(password) < 8 || len(password) > 20 {
		return errors.New("密码长度必须在8-20位之间")
	}

	// 检查是否包含字母和数字
	hasLetter := false
	hasNumber := false

	for _, char := range password {
		if unicode.IsLetter(char) {
			hasLetter = true
		}
		if unicode.IsNumber(char) {
			hasNumber = true
		}
	}

	if !hasLetter || !hasNumber {
		return errors.New("密码必须包含字母和数字")
	}

	return nil
}

// ValidateNickname 验证昵称
func ValidateNickname(nickname string) error {
	if nickname == "" {
		return errors.New("昵称不能为空")
	}

	if len(nickname) < 2 || len(nickname) > 20 {
		return errors.New("昵称长度必须在2-20个字符之间")
	}

	return nil
}
