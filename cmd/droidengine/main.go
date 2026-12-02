package main

import (
	"flag"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/aryasatyan666/DroidEngine/internal/api"
	"github.com/aryasatyan666/DroidEngine/internal/system"
	"github.com/aryasatyan666/DroidEngine/internal/updater"
)

const Version = "0.0.1-dev"

func main() {
	if len(os.Args) < 2 {
		showHelp()
		return
	}

	switch os.Args[1] {

	case "version", "--version":
		fmt.Println("DroidEngine", Version)

	case "info":
		system.ShowInfo()

	case "check":
		if !system.Check() {
			os.Exit(1)
		}

	case "status":
		status, err := api.GetStatus()
		if err != nil {
			fail(err)
		}

		fmt.Println("DroidEngine Status")
		fmt.Println("Engine  :", status.Name)
		fmt.Println("Version :", status.Version)
		fmt.Println("State   :", status.State)
		fmt.Println("PID     :", status.PID)

	case "create":
		if len(os.Args) < 3 {
			fmt.Println("Usage: droidengine create <name> [--cpu 2 --ram 2048]")
			os.Exit(1)
		}

		name := os.Args[2]

		flags := flag.NewFlagSet("create", flag.ExitOnError)
		cpu := flags.Int("cpu", 2, "CPU allocation")
		ram := flags.Int("ram", 2048, "RAM in MB")

		flags.Parse(os.Args[3:])

		if flags.NArg() != 0 {
			fail(fmt.Errorf("unexpected arguments"))
		}

		item, err := api.CreateInstance(name, *cpu, *ram)
		if err != nil {
			fail(err)
		}

		fmt.Println("[OK] Instance created:", item.Name)
		fmt.Println("CPU   :", item.CPU)
		fmt.Println("RAM   :", item.RAM, "MB")
		fmt.Println("State :", item.State)

	case "config":
		if len(os.Args) < 3 {
			fmt.Println("Usage: droidengine config <name> --cpu 2 --ram 2048")
			os.Exit(1)
		}

		name := os.Args[2]

		flags := flag.NewFlagSet("config", flag.ExitOnError)
		cpu := flags.Int("cpu", 0, "CPU allocation")
		ram := flags.Int("ram", 0, "RAM in MB")

		flags.Parse(os.Args[3:])

		if flags.NArg() != 0 || *cpu < 1 || *ram < 128 {
			fail(fmt.Errorf("specify both CPU and RAM"))
		}

		item, err := api.ConfigureInstance(name, *cpu, *ram)
		if err != nil {
			fail(err)
		}

		fmt.Println("[OK] Configuration updated:", item.Name)
		fmt.Println("CPU :", item.CPU)
		fmt.Println("RAM :", item.RAM, "MB")

	case "delete":
		if len(os.Args) != 3 {
			fmt.Println("Usage: droidengine delete <name>")
			os.Exit(1)
		}

		err := api.DeleteInstance(os.Args[2])
		if err != nil {
			fail(err)
		}

		fmt.Println("[OK] Instance deleted:", os.Args[2])

	case "list", "ls":
		items, err := api.ListInstances()
		if err != nil {
			fail(err)
		}

		if len(items) == 0 {
			fmt.Println("No instances found.")
			return
		}

		writer := tabwriter.NewWriter(
			os.Stdout, 0, 4, 3, ' ', 0,
		)

		fmt.Fprintln(writer, "NAME\tCPU\tRAM\tSTATE")

		for _, item := range items {
			fmt.Fprintf(
				writer,
				"%s\t%d\t%d MB\t%s\n",
				item.Name,
				item.CPU,
				item.RAM,
				item.State,
			)
		}

		writer.Flush()

	// GitHub API integration
	case "update":
		if len(os.Args) != 3 || os.Args[2] != "check" {
			fmt.Println("Usage: droidengine update check")
			os.Exit(1)
		}

		fmt.Println("Checking GitHub for updates...")

		tags, err := updater.FetchTags()
		if err != nil {
			fail(err)
		}

		fmt.Println("[OK] Connected to GitHub API")
		fmt.Println("Current version:", Version)

		if len(tags) == 0 {
			fmt.Println("No versions found.")
			return
		}

		fmt.Println("Available versions:")
		for _, tag := range tags {
			fmt.Println(" -", tag.Name)
		}

	case "help", "--help":
		showHelp()

	default:
		fmt.Println("Unknown command:", os.Args[1])
		os.Exit(1)
	}
}

func fail(err error) {
	fmt.Println("[ERROR]", err)
	os.Exit(1)
}

func showHelp() {
	fmt.Println("DroidEngine", Version)
	fmt.Println("Android Container Platform for Linux")
	fmt.Println()
	fmt.Println("Usage: droidengine <command>")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  version        Show engine version")
	fmt.Println("  info           Show system information")
	fmt.Println("  check          Check system compatibility")
	fmt.Println("  status         Show daemon status")
	fmt.Println("  create <name>  Create instance")
	fmt.Println("  config <name>  Configure CPU and RAM")
	fmt.Println("  delete <name>  Delete instance")
	fmt.Println("  list, ls       List all instances")
	fmt.Println("  update check   Check for updates")
	fmt.Println("  help           Show available commands")
}
