package main

import (
	"log"

	"github.com/aryasatyan666/DroidEngine/internal/runtime"
)

func main() {
	if err := runtime.CheckRuntime(); err != nil {
		log.Fatal(err)
	}
}
