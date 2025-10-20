package encryptation

type InterfaceEncrypt interface {
	Encrypt(message string, password string) string
}
