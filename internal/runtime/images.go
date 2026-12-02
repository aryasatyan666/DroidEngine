package runtime

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	containerd "github.com/containerd/containerd/v2/client"
	"github.com/containerd/containerd/v2/pkg/namespaces"
)

// Menampilkan image yang tersedia
func ListImages() error {
	client, err := Connect()
	if err != nil {
		return err
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	ctx = namespaces.WithNamespace(ctx, Namespace)

	images, err := client.ListImages(ctx)
	if err != nil {
		return err
	}

	if len(images) == 0 {
		fmt.Println("No images installed.")
		return nil
	}

	writer := tabwriter.NewWriter(
		os.Stdout, 0, 4, 3, ' ', 0,
	)

	fmt.Fprintln(writer, "IMAGE\tSIZE")

	for _, image := range images {
		size, err := image.Size(ctx)

		if err != nil {
			fmt.Fprintf(writer, "%s\tUnknown\n", image.Name())
			continue
		}

		fmt.Fprintf(writer, "%s\t%.2f MB\n",
			image.Name(),
			float64(size)/1024/1024,
		)
	}

	return writer.Flush()
}

// Download dan unpack image
func PullImage(name string) error {
	client, err := Connect()
	if err != nil {
		return err
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Minute,
	)
	defer cancel()

	ctx = namespaces.WithNamespace(ctx, Namespace)

	fmt.Println("[INFO] Downloading image:", name)

	image, err := client.Pull(
		ctx,
		name,
		containerd.WithPullUnpack,
	)

	if err != nil {
		return err
	}

	fmt.Println("[OK] Image installed:", image.Name())

	return nil
}
