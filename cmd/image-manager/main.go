package main

import (
	"fmt"
	"log"
	"os"

	"github.com/aryasatyan666/DroidEngine/internal/runtime"
)

func main() {
	if len(os.Args) < 2 {
		showHelp()
		return
	}

	switch os.Args[1] {

	case "images", "list":
		if err := runtime.ListImages(); err != nil {
			log.Fatal(err)
		}

	case "pull":
		if len(os.Args) != 3 {
			log.Fatal("Usage: image-manager pull <image>")
		}

		if err := runtime.PullImage(os.Args[2]); err != nil {
			log.Fatal(err)
		}

	case "help", "--help":
		showHelp()

	default:
		log.Fatal("Unknown command: ", os.Args[1])
	}
}

func showHelp() {
	fmt.Println("DroidEngine Image Manager")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  images        List installed images")
	fmt.Println("  pull <image>  Download image")
	fmt.Println("  help          Show available commands")
}
