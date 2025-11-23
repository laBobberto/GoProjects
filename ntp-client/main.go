package main

import (
	"fmt"
	"os"

	"github.com/beevik/ntp"
)

func main() {
	os.Exit(run())
}

func run() int {
	time, err := ntp.Time("pool.ntp.org")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	fmt.Println(time)
	return 0
}
