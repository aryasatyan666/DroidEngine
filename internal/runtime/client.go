package runtime

import (
	"context"
	"fmt"
	"time"

	containerd "github.com/containerd/containerd/v2/client"
	"github.com/containerd/containerd/v2/pkg/namespaces"
)

const Socket = "/run/droidengine-runtime/containerd.sock"
const Namespace = "droidengine"

func Connect() (*containerd.Client, error) {
	return containerd.New(Socket)
}

func CheckRuntime() error {
	client, err := Connect()
	if err != nil {
		return err
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	ctx = namespaces.WithNamespace(ctx, Namespace)

	version, err := client.Version(ctx)
	if err != nil {
		return err
	}

	fmt.Println("DroidEngine Runtime")
	fmt.Println("Runtime   : containerd")
	fmt.Println("Version   :", version.Version)
	fmt.Println("Namespace :", Namespace)
	fmt.Println("Socket    :", Socket)
	fmt.Println("State     : Connected")

	return nil
}
