package utils

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

func PanicErr(err error) {
	if err != nil {
		panic(err)
	}
}

func GetPwdSha256(pwd string) (sha256String string) {
	hash := sha256.Sum256([]byte(pwd))
	return fmt.Sprintf("%x", hash)
}

func GetFileSha1(file *os.File) (sha1String string, err error) {
	file.Seek(0, 0)
	hasher := sha1.New()

	// 复制文件内容到hasher
	_, err = io.Copy(hasher, file)
	if err != nil {
		return "", err
	}
	// 计算sha1值并转换为十六进制字符串
	sha1Bytes := hasher.Sum(nil)
	return fmt.Sprintf("%x", sha1Bytes), nil
}

func IsValidFileName(filename string) bool {
	// 检查文件名是否为空
	if filename == "" {
		return false
	}

	// 检查文件名长度（例如限制在255个字符以内）
	if len(filename) > 255 {
		return false
	}

	// 检查是否包含非法字符
	illegalChars := []string{"/", "\\", "..", ":", "*", "?", "\"", "<", ">", "|"}
	for _, char := range illegalChars {
		if strings.Contains(filename, char) {
			return false
		}
	}

	// 检查是否以点开头（隐藏文件）
	if strings.HasPrefix(filename, ".") {
		return false
	}

	// 检查特殊文件名
	if filename == "." || filename == ".." {
		return false
	}

	return true
}

func DecodeJson(r io.ReadCloser, v any) error {
	defer r.Close()
	decoder := json.NewDecoder(r)
	return decoder.Decode(v)
}
