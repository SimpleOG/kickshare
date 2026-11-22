package main

import (
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/ed25519"
)

func main() {
	_, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(base64.StdEncoding.EncodeToString(priv.Seed()))
}
