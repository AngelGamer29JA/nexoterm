// NexoTerm is a graphical terminal, SSH and SFTP client for Linux.
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"log"

	"nexoterm.local/nexoterm/internal/app"
)

const version = "0.1.0"

//go:embed packaging/nexoterm.png
var icon []byte

func main() {
	printVersion := flag.Bool("version", false, "muestra la versión")
	flag.Parse()
	if *printVersion {
		fmt.Printf("NexoTerm %s (MIT)\n", version)
		return
	}
	if err := app.Run(version, icon); err != nil {
		log.Fatal(err)
	}
}
