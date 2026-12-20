package main

import (
	"fmt"
	"os"

	"golang.org/x/oauth2/jws"
)

func main() {
	fmt.Println(jws.Verify(os.Args[1], nil))
}
