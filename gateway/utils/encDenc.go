package utils

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
	l "assessment.com/gateway/utils/logger"
)

var KEY = "my32digitkey12345678901234567890"
var IV = "my16digitIvKey12"

func InitKey(key string){
	KEY = key
}

// GetAESDecrypted decrypts given text in AES 256 CBC
func AESDecrypted(encrypted string) (value string, err error) {
	key := KEY
	iv := key[0:16]
	// iv := IV

	ciphertext, err := base64.StdEncoding.DecodeString(encrypted)

	if err != nil {
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, nil, "failed base64 decode")
		return
	}

	block, err := aes.NewCipher([]byte(key))

	if err != nil {
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, nil, "failed aes new Chiper")
		return
	}

	if len(ciphertext)%aes.BlockSize != 0 {
		err = fmt.Errorf("block size cant be zero")
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, nil, "error block size")
		return
	}

	mode := cipher.NewCBCDecrypter(block, []byte(iv))
	mode.CryptBlocks(ciphertext, ciphertext)
	ciphertext = PKCS5UnPad(ciphertext)

	value = string(ciphertext)

	return
}

// PKCS5UnPadding  pads a certain blob of data with necessary data to be used in AES block cipher
func PKCS5UnPad(src []byte) []byte {
	length := len(src)
	unpadding := int(src[length-1])

	return src[:(length - unpadding)]
}

// GetAESEncrypted encrypts given text in AES 256 CBC
func AESEncrypted(plaintext string) (value string, err error) {
	key := KEY
	// iv := "my16digitIvKey12"
	iv := key[0:16]
	// iv := IV

	var plainTextBlock []byte
	length := len(plaintext)

	// if length%16 != 0 {
	extendBlock := 16 - (length % 16)
	plainTextBlock = make([]byte, length+extendBlock)
	copy(plainTextBlock[length:], bytes.Repeat([]byte{uint8(extendBlock)}, extendBlock))
	// } else {
	// 	plainTextBlock = make([]byte, length)
	// }

	copy(plainTextBlock, plaintext)
	block, err := aes.NewCipher([]byte(key))

	if err != nil {
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, nil, "failed aes new Chiper")
		return
	}

	ciphertext := make([]byte, len(plainTextBlock))
	mode := cipher.NewCBCEncrypter(block, []byte(iv))
	mode.CryptBlocks(ciphertext, plainTextBlock)

	str := base64.StdEncoding.EncodeToString(ciphertext)

	value = str

	return
}
