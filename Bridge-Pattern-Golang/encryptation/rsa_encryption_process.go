package encryptation

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"os"
)

type RSAEncryption struct{}

func NewRSAEncryption() *RSAEncryption {
	return &RSAEncryption{}
}

func (rSAEncrypt *RSAEncryption) Encrypt(message string, password string) string {
	secretMessage := []byte(message)

	rng := rand.Reader

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating key: %s\n", err)
		return ""
	}

	privateKeyBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateKeyBytes,
	})

	fmt.Println("Private Key:")
	fmt.Println(string(privateKeyPEM))

	ciphertext, err := rsa.EncryptPKCS1v15(rng, &privateKey.PublicKey, secretMessage)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error from encryption: %s\n", err)
		return ""
	}

	// Se convierte []byte a un string base 64
	return base64.StdEncoding.EncodeToString(ciphertext)
}

//Desencriptar https://anycript.com/crypto/rsa

// Revisa que se esten implementado los metodos de la interfaz
var _ InterfaceEncrypt = &RSAEncryption{}
