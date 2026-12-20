package main

import (
	"fmt"
	"os"

	shizuku "github.com/mole-squad/shizuku"
	"github.com/mole-squad/shizuku/programs/bat"
	"github.com/mole-squad/shizuku/programs/lsd"
)

func main() {
	b := shizuku.New(
		shizuku.WithPrograms(bat.New(), lsd.New()),
	)

	if err := b.Command().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
