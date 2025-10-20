package implementation

import "github.com/Guorti/Software-Design-Patterns/encryptation"

type BridgeMessageEncryption struct {
	encryptProcess encryptation.InterfaceEncrypt
}

func NewBridgeMessageEncryption(encryptProcess encryptation.InterfaceEncrypt) *BridgeMessageEncryption {
	return &BridgeMessageEncryption{
		encryptProcess: encryptProcess,
	}
}

func (b *BridgeMessageEncryption) EncryptMessage(message string, password string) string {
	return b.encryptProcess.Encrypt(message, password)
}

// Revisa que se esten implementado los metodos de la interfaz
var _ interfaceMessageEncryption = &BridgeMessageEncryption{}
