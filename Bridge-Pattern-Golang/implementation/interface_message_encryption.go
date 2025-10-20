package implementation

type interfaceMessageEncryption interface {
	EncryptMessage(message string, password string) string
}
