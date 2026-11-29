//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "nosleep só funciona no Windows (compile com GOOS=windows)")
	os.Exit(1)
}
