package main

import (
	"fmt"

	"github.com/Guorti/Software-Design-Patterns/encryptation"
	"github.com/Guorti/Software-Design-Patterns/implementation"
)

func main() {

	SinFormato := implementation.NewBridgeMessageEncryption(encryptation.NewNoEncryption())
	FormatoRSA := implementation.NewBridgeMessageEncryption(encryptation.NewRSAEncryption())

	const message string = "<Curso><Nombre>Patrones de Diseño de Software</Nombre></Curso>"

	messageNoFormat := SinFormato.EncryptMessage(message, "password123")
	fmt.Println(messageNoFormat)

	messageRSA := FormatoRSA.EncryptMessage(message, "password123")
	fmt.Println(messageRSA)

}
