package main

import (
	"bytes"
	"file-encryption/filecrypt"
	"fmt"
	"os"

	"golang.org/x/term"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(0)
	}

	function := os.Args[1]

	switch function {
	case "help":
		printHelp()

	case "encrypt":
		encrypt()

	case "decrypt":
		decrypt()

	default:
		fmt.Println("Run \"encrypt\" to encrypt a file, and \"decrypt\" to decrypt a file")
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println("file encryption")
	fmt.Println("simple file encrypter for your day to day needs")
	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("")
	fmt.Println("\tgo run . encrypt /path/to/your/file")
	fmt.Println("")
	fmt.Println("Commands:")
	fmt.Println("")
	fmt.Println("\t encrypt\tEncrypts a file given a password")
	fmt.Println("\t decrypt\tTries to decrypts a file using a password")
	fmt.Println("\t help\t\t Displays help text")
	fmt.Println("")
}

func encrypt() {
	if len(os.Args) < 3 {
		fmt.Println("missing the path to file. For more info run go run . \"help\"")
		os.Exit(0)
	}

	file := os.Args[2]

	if !validateFile(file) {
		panic("File not found")
	}

	password := getPassword()

	fmt.Println("\nEncrypting...")

	filecrypt.Encrypt(file, password)

	fmt.Println("File successfully protected")
}

func decrypt() {
	if len(os.Args) < 3 {
		fmt.Println("missing the path to file. For more info run go run . \"help\"")
		os.Exit(0)
	}

	file := os.Args[2]

	if !validateFile(file) {
		panic("File not found")
	}

	password := getPassword()

	fmt.Println("\nDecrypting...")

	filecrypt.Decrypt(file, password)

	fmt.Println("File successfully decrypted")
}

func getPassword() []byte {
	fmt.Print("Enter your password: ")
	password, _ := term.ReadPassword(0)

	fmt.Print("\nRe-enter the password: ")
	confirmPassword, _ := term.ReadPassword(0)

	if !validatePassword(password, confirmPassword) {
		fmt.Print("\nPassword do not match. Please try again!\n")
		return getPassword()
	}

	return password
}

func validateFile(file string) bool {
	if _, err := os.Stat(file); os.IsNotExist(err) {
		return false
	}
	return true
}

func validatePassword(password, confirmPassword []byte) bool {
	return bytes.Equal(password, confirmPassword)
}
