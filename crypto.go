package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/crypto/scrypt"
)

const (
	saltSize    = 32
	nonceSize   = 12
	keySize     = 32
	nameLenSize = 2
)

func deriveKey(password string, salt []byte) ([]byte, error) {
	return scrypt.Key([]byte(password), salt, 1<<15, 8, 1, keySize)
}

func randomHexName() (string, error) {
	b := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b), nil
}

func sealData(key, nonce, plaintext []byte) []byte {
	block, _ := aes.NewCipher(key)
	aesGCM, _ := cipher.NewGCM(block)
	return aesGCM.Seal(nil, nonce, plaintext, nil)
}

func openData(key, nonce, ciphertext []byte) ([]byte, error) {
	block, _ := aes.NewCipher(key)
	aesGCM, _ := cipher.NewGCM(block)
	return aesGCM.Open(nil, nonce, ciphertext, nil)
}

func encryptFile(inputPath, outputPath, password string) error {
	inFile, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("打开输入文件失败: %w", err)
	}
	defer inFile.Close()

	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer outFile.Close()

	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return fmt.Errorf("生成salt失败: %w", err)
	}
	if _, err := outFile.Write(salt); err != nil {
		return err
	}

	key, err := deriveKey(password, salt)
	if err != nil {
		return fmt.Errorf("密钥派生失败: %w", err)
	}

	// 加密原始文件名
	origName := filepath.Base(inputPath)
	nameNonce := make([]byte, nonceSize)
	if _, err := io.ReadFull(rand.Reader, nameNonce); err != nil {
		return fmt.Errorf("生成nonce失败: %w", err)
	}
	encryptedName := sealData(key, nameNonce, []byte(origName))
	if _, err := outFile.Write(nameNonce); err != nil {
		return err
	}
	nameLen := make([]byte, nameLenSize)
	binary.BigEndian.PutUint16(nameLen, uint16(len(encryptedName)))
	if _, err := outFile.Write(nameLen); err != nil {
		return err
	}
	if _, err := outFile.Write(encryptedName); err != nil {
		return err
	}

	// 加密文件内容
	contentNonce := make([]byte, nonceSize)
	if _, err := io.ReadFull(rand.Reader, contentNonce); err != nil {
		return fmt.Errorf("生成nonce失败: %w", err)
	}
	if _, err := outFile.Write(contentNonce); err != nil {
		return err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return fmt.Errorf("创建AES cipher失败: %w", err)
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf("创建GCM失败: %w", err)
	}

	buf := make([]byte, 64*1024)
	for {
		n, err := inFile.Read(buf)
		if n > 0 {
			encrypted := aesGCM.Seal(nil, contentNonce, buf[:n], nil)
			if _, err := outFile.Write(encrypted); err != nil {
				return err
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("读取文件失败: %w", err)
		}
	}

	return nil
}

func decryptFile(inputPath, outputDir, password string) (string, error) {
	inFile, err := os.Open(inputPath)
	if err != nil {
		return "", fmt.Errorf("打开输入文件失败: %w", err)
	}
	defer inFile.Close()

	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(inFile, salt); err != nil {
		return "", fmt.Errorf("读取salt失败: %w", err)
	}

	key, err := deriveKey(password, salt)
	if err != nil {
		return "", fmt.Errorf("密钥派生失败: %w", err)
	}

	// 解密文件名
	nameNonce := make([]byte, nonceSize)
	if _, err := io.ReadFull(inFile, nameNonce); err != nil {
		return "", fmt.Errorf("读取文件名nonce失败: %w", err)
	}
	nameLenBuf := make([]byte, nameLenSize)
	if _, err := io.ReadFull(inFile, nameLenBuf); err != nil {
		return "", fmt.Errorf("读取文件名长度失败: %w", err)
	}
	nameLen := binary.BigEndian.Uint16(nameLenBuf)
	encryptedName := make([]byte, nameLen)
	if _, err := io.ReadFull(inFile, encryptedName); err != nil {
		return "", fmt.Errorf("读取加密文件名失败: %w", err)
	}
	origNameBytes, err := openData(key, nameNonce, encryptedName)
	if err != nil {
		return "", fmt.Errorf("解密失败，密码错误或文件已损坏")
	}

	// 解密文件内容
	contentNonce := make([]byte, nonceSize)
	if _, err := io.ReadFull(inFile, contentNonce); err != nil {
		return "", fmt.Errorf("读取内容nonce失败: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("创建AES cipher失败: %w", err)
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("创建GCM失败: %w", err)
	}

	outputPath := filepath.Join(outputDir, string(origNameBytes))
	outFile, err := os.Create(outputPath)
	if err != nil {
		return "", fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer outFile.Close()

	buf := make([]byte, 64*1024+aesGCM.Overhead())
	for {
		n, err := inFile.Read(buf)
		if n > 0 {
			plaintext, err := aesGCM.Open(nil, contentNonce, buf[:n], nil)
			if err != nil {
				return "", fmt.Errorf("解密失败，密码错误或文件已损坏")
			}
			if _, err := outFile.Write(plaintext); err != nil {
				return "", err
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("读取文件失败: %w", err)
		}
	}

	return outputPath, nil
}
