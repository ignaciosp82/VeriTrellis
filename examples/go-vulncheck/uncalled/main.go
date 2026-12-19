package main

import (
	"fmt"

	"golang.org/x/oauth2/jws"
)

func main() {
	fmt.Println(jws.Header{Algorithm: "RS256", Typ: "JWT"})
}
