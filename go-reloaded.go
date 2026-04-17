package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	// fmt.Println("Hello")
	err := createFile("sample.txt", []byte{})
	if err != nil {
		fmt.Println("Unable to create file")
	}
	// fmt.Println("New file created")
	fmt.Println(hexToDec("fff"))
	fmt.Println(binToDec("0110100"))

}

func createFile(path string, data []byte) error {
	err := os.WriteFile(path, data, 0644)

	if err != nil {
		return err
	}
	return nil

}

func readFile(path string) ([]byte, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		log.Fatal("Unable to read file")
	}

	return file, nil
}

// func modifyText() {

// }

func hexToDec(hex string) (int64, error) {
	decimal, err := strconv.ParseInt(hex, 16, 64)
	if err != nil {
		return 0, nil
	}
	return decimal, nil
}

func binToDec(binary string) (int64, error) {
	decimal, err := strconv.ParseInt(binary, 2, 64)
	if err != nil {
		return 0, nil
	}
	return decimal, nil
}
