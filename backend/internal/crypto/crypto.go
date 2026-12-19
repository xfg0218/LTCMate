package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"io"
	"log"
	"os"
)

var aesKey []byte
var aesKeyFromEnv bool

func Init() {
	key := os.Getenv("LTC_AES_KEY")
	if key == "" {
		// P0-4 凭据治理对齐：AES 回退密钥与 JWT 策略一致，启动时打印警告
		log.Println("[安全警告] 未设置 LTC_AES_KEY：使用源码内置回退密钥，生产环境请务必配置环境变量")
		key = "0123456789abcdef0123456789abcdef" // 开发环境默认密钥（32字节）
		aesKeyFromEnv = false
	} else {
		aesKeyFromEnv = true
	}
	if len(key) < 32 {
		key = key + string(make([]byte, 32-len(key)))
	}
	aesKey = []byte(key[:32])
}

// AESKeyExternalized 返回 AES 密钥是否来自环境变量（与 JWT 策略对齐）
func AESKeyExternalized() bool {
	return aesKeyFromEnv
}

func Encrypt(plaintext string) string {
	if plaintext == "" || len(aesKey) == 0 {
		return plaintext
	}
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return plaintext
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return plaintext
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return plaintext
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return "enc:" + base64.StdEncoding.EncodeToString(ciphertext)
}

func Decrypt(ciphertext string) string {
	if ciphertext == "" || len(aesKey) == 0 {
		return ciphertext
	}
	if len(ciphertext) < 4 || ciphertext[:4] != "enc:" {
		return ciphertext // 未加密的旧数据，原样返回
	}
	data, err := base64.StdEncoding.DecodeString(ciphertext[4:])
	if err != nil {
		return ciphertext
	}
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return ciphertext
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return ciphertext
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return ciphertext
	}
	nonce, data := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, data, nil)
	if err != nil {
		return ciphertext
	}
	return string(plaintext)
}

func IsEncrypted(s string) bool {
	return len(s) >= 4 && s[:4] == "enc:"
}
