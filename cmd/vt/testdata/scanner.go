// The scanner fixture emits a recorded report and exits with the requested status.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	code, err := strconv.Atoi(os.Args[2])
	if err != nil {
		panic(err)
	}
	fmt.Print(strings.ReplaceAll(string(data), "/project/", ""))
	os.Exit(code)
}
