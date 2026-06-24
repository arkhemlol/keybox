package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

// version, commit, and buildTime are set at build time via ldflags.
var (
	version   string
	commit    string
	buildTime string
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(0)
	}

	switch os.Args[1] {
	case "-v", "-version", "--version":
		printVersion()
	case "-h", "-help", "--help":
		printUsage()
	case "serve":
		cmdServe(os.Args[2:])
	case "set":
		cmdSet(os.Args[2:])
	case "get":
		cmdGet(os.Args[2:])
	case "unlink":
		cmdUnlink(os.Args[2:])
	case "move":
		cmdMove(os.Args[2:])
	case "list":
		cmdList(os.Args[2:])
	case "info":
		cmdInfo(os.Args[2:])
	case "renew":
		cmdRenew(os.Args[2:])
	case "lock":
		cmdLock(os.Args[2:])
	case "unlock":
		cmdUnlock(os.Args[2:])
	case "retire":
		cmdRetire(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "keybox: unknown command %q\nRun 'keybox --help' for usage.\n", os.Args[1])
		os.Exit(1)
	}
}

// ---------- serve ----------

func cmdServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: keybox serve\n\nStart the keybox daemon.\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	if fs.NArg() != 0 {
		fs.Usage()
		os.Exit(2)
	}

	fmt.Println("TODO: serve — start the keybox daemon")
}

// ---------- set ----------

func cmdSet(args []string) {
	fs := flag.NewFlagSet("set", flag.ExitOnError)
	var fromFile string
	fs.StringVar(&fromFile, "from-file", "", "read secret value from `path` instead of stdin/TTY prompt")

	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: keybox set [--from-file path] <app> <key>\n\n"+
			"Store a secret. The value is read from:\n"+
			"  1. Interactive TTY prompt (if stdin is a terminal, echo disabled)\n"+
			"  2. Stdin pipe           (if stdin is a pipe)\n"+
			"  3. --from-file          (reads the file at the given path)\n\n"+
			"The value is NEVER accepted as a positional argument.\n\n"+
			"Flags:\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	if fs.NArg() != 2 {
		fs.Usage()
		os.Exit(2)
	}

	app := fs.Arg(0)
	key := fs.Arg(1)
	_ = fromFile

	fmt.Printf("TODO: set — app=%s key=%s from-file=%q\n", app, key, fromFile)
}

// ---------- get ----------

func cmdGet(args []string) {
	fs := flag.NewFlagSet("get", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: keybox get <app> <key>\n\nRetrieve a secret.\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	if fs.NArg() != 2 {
		fs.Usage()
		os.Exit(2)
	}

	app := fs.Arg(0)
	key := fs.Arg(1)

	fmt.Printf("TODO: get — app=%s key=%s\n", app, key)
}

// ---------- unlink ----------

func cmdUnlink(args []string) {
	fs := flag.NewFlagSet("unlink", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: keybox unlink <app> <key>\n\nRemove a secret.\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	if fs.NArg() != 2 {
		fs.Usage()
		os.Exit(2)
	}

	app := fs.Arg(0)
	key := fs.Arg(1)

	fmt.Printf("TODO: unlink — app=%s key=%s\n", app, key)
}

// ---------- move ----------

func cmdMove(args []string) {
	fs := flag.NewFlagSet("move", flag.ExitOnError)
	var exclude bool
	fs.BoolVar(&exclude, "e", false, "exclude (unlink) key from source app after move")
	fs.BoolVar(&exclude, "exclude", false, "exclude (unlink) key from source app after move")

	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: keybox move [-e] <source_app> <dest_app> <key>\n\n"+
			"Move (link) a key to another app's keyring.\n\n"+
			"Flags:\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	if fs.NArg() != 3 {
		fs.Usage()
		os.Exit(2)
	}

	srcApp := fs.Arg(0)
	destApp := fs.Arg(1)
	key := fs.Arg(2)

	fmt.Printf("TODO: move — src=%s dest=%s key=%s exclude=%v\n", srcApp, destApp, key, exclude)
}

// ---------- list ----------

func cmdList(args []string) {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: keybox list [<app>]\n\nList app namespaces and their keys as a tree.\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	if fs.NArg() > 1 {
		fs.Usage()
		os.Exit(2)
	}

	app := fs.Arg(0) // empty string when omitted

	fmt.Printf("TODO: list — app=%q\n", app)
}

// ---------- info ----------

func cmdInfo(args []string) {
	fs := flag.NewFlagSet("info", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: keybox info <app> <key>\n\nShow key metadata (TTL, size, keyring).\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	if fs.NArg() != 2 {
		fs.Usage()
		os.Exit(2)
	}

	app := fs.Arg(0)
	key := fs.Arg(1)

	fmt.Printf("TODO: info — app=%s key=%s\n", app, key)
}

// ---------- renew ----------

func cmdRenew(args []string) {
	fs := flag.NewFlagSet("renew", flag.ExitOnError)
	var ttl time.Duration
	fs.DurationVar(&ttl, "ttl", 0, "new time-to-live for the key (e.g. 1h30m, 24h)")

	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: keybox renew --ttl <duration> <app> <key>\n\n"+
			"Renew a secret's payload and re-arm its TTL.\n\n"+
			"Flags:\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	if fs.NArg() != 2 {
		fs.Usage()
		os.Exit(2)
	}
	if ttl <= 0 {
		fmt.Fprintf(os.Stderr, "keybox renew: --ttl is required and must be positive\n")
		os.Exit(2)
	}

	app := fs.Arg(0)
	key := fs.Arg(1)

	fmt.Printf("TODO: renew — app=%s key=%s ttl=%s\n", app, key, ttl)
}

// ---------- lock ----------

func cmdLock(args []string) {
	fs := flag.NewFlagSet("lock", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: keybox lock\n\nLock the agent, clearing in-process metadata.\n")
	}
	fs.Parse(args)

	if fs.NArg() != 0 {
		fs.Usage()
		os.Exit(2)
	}

	fmt.Println("TODO: lock — lock the agent")
}

// ---------- unlock ----------

func cmdUnlock(args []string) {
	fs := flag.NewFlagSet("unlock", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: keybox unlock\n\n"+
			"Unlock the agent. In passphrase mode, prompts interactively\n"+
			"when attached to a TTY, or uses the KEYBOXD_ASKPASS helper.\n")
	}
	fs.Parse(args)

	if fs.NArg() != 0 {
		fs.Usage()
		os.Exit(2)
	}

	fmt.Println("TODO: unlock — unlock the agent")
}

// ---------- retire ----------

func cmdRetire(args []string) {
	fs := flag.NewFlagSet("retire", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage: keybox retire <app>\n\nRemove an app namespace from the agent.\n")
	}
	fs.Parse(args)

	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}

	app := fs.Arg(0)

	fmt.Printf("TODO: retire — app=%s\n", app)
}

// ---------- top-level helpers ----------

func printVersion() {
	fmt.Printf("keybox %s (commit %s, built %s)\n", version, commit, buildTime)
}

func printUsage() {
	fmt.Print(`Usage: keybox <command> [arguments]

Commands:
  serve     Start the keybox daemon
  set       Store a secret
  get       Retrieve a secret
  unlink    Remove a secret
  move      Link a key to another app's keyring
  list      List app namespaces and keys
  info      Show key metadata (TTL, size, keyring)
  renew     Renew a secret and re-arm its TTL
  lock      Lock the agent
  unlock    Unlock the agent
  retire    Remove an app namespace

Flags:
  -v, --version   Print version information
  -h, --help      Print this help message

Run 'keybox <command> --help' for details on a specific command.
`)
}
