package main

import (
	"eden-nsp-inspect/internal/pfs0"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: nsp-inspect <file.nsp>")
		os.Exit(2)
	}
	h, err := pfs0.ReadHeader(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Magic=%s Files=%d StrTable=%dB\n", h.Magic, h.FileCount, h.StrTableSize)
}
