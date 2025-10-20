package encryptation

type NoEncryption struct{}

func NewNoEncryption() *NoEncryption {
	return &NoEncryption{}
}

func (nE *NoEncryption) Encrypt(message string, password string) string {
	return message
}

// Revisa que se esten implementado los metodos de la interfaz
var _ InterfaceEncrypt = &NoEncryption{}
