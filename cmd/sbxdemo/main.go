// Command sbxdemo lists your Docker cloud sandboxes, or creates a shell
// sandbox, runs a command in it and deletes it again.
//
//	export DOCKER_API_TOKEN=<JWT>     # e.g. $(sbx-token)
//	sbxdemo list
//	sbxdemo shell                   # create, run uname -a, delete
//	sbxdemo shell -keep             # ... and leave it running
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"text/tabwriter"
	"time"

	sandbox "github.com/docker/sandbox-sdk/go"
)

// envToken reads the bearer token from an environment variable each time
// the SDK asks for one. It reports no expiry, so the SDK sends the token
// until the API answers 401 and only then asks again. That also works when
// the variable holds a sandbox proxy placeholder whose exp claim means
// nothing.
type envToken string

func (e envToken) Token(context.Context) (sandbox.Token, error) {
	v := os.Getenv(string(e))
	if v == "" {
		return sandbox.Token{}, fmt.Errorf("%s is not set", string(e))
	}
	return sandbox.Token{Value: v}, nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "sbxdemo:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	global := flag.NewFlagSet("sbxdemo", flag.ExitOnError)
	tokenVar := global.String("token-env", "DOCKER_API_TOKEN", "environment variable that holds the bearer token")
	apiURL := global.String("api", "", "API base URL (default: production, https://public-api.docker.com)")
	global.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: sbxdemo [-token-env VAR] [-api URL] list|shell [-keep]")
		global.PrintDefaults()
	}
	_ = global.Parse(os.Args[1:])
	if global.NArg() == 0 {
		global.Usage()
		os.Exit(2)
	}

	opts := []sandbox.CloudOption{}
	if *apiURL != "" {
		// No Hub login URL: we never exchange a PAT here.
		opts = append(opts, sandbox.WithEndpoints(*apiURL, ""))
	}
	client, err := sandbox.NewCloudClient(sandbox.TokenAuth(envToken(*tokenVar)), opts...)
	if err != nil {
		return err
	}

	switch cmd, args := global.Arg(0), global.Args()[1:]; cmd {
	case "list":
		return list(ctx, client)
	case "shell":
		fs := flag.NewFlagSet("shell", flag.ExitOnError)
		keep := fs.Bool("keep", false, "leave the sandbox running")
		_ = fs.Parse(args)
		return shell(ctx, client, *keep)
	default:
		global.Usage()
		os.Exit(2)
	}
	return nil
}

func list(ctx context.Context, client *sandbox.Client) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNAME\tSTATUS")
	n := 0
	for box, err := range client.Sandboxes.List(ctx, sandbox.SandboxListOptions{}) {
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", box.ID(), box.DisplayName(), box.Status())
		n++
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Printf("%d sandbox(es)\n", n)
	return nil
}

func shell(ctx context.Context, client *sandbox.Client, keep bool) error {
	name := "sbxdemo-" + time.Now().Format("20060102-150405")
	fmt.Println("creating", name, "...")
	box, err := client.Sandboxes.Create(ctx,
		sandbox.WithDisplayName(name),
		sandbox.WithKit("sbx/shell:latest"),
	)
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	fmt.Println("created", box.ID(), "status", box.Status())

	if !keep {
		defer func() {
			// Delete even after Ctrl-C, with a fresh deadline.
			dctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
			defer cancel()
			if err := box.Delete(dctx); err != nil {
				fmt.Fprintln(os.Stderr, "delete:", err)
				return
			}
			fmt.Println("deleted", box.ID())
		}()
	}

	// Exec is one plain POST /exec. Output, Run and CombinedOutput attach to
	// the process over a WebSocket, which fails behind the sandbox proxy.
	res, err := box.Command("sh", "-c", "uname -a; id; head -2 /etc/os-release").Exec(ctx)
	if err != nil {
		return fmt.Errorf("exec: %w", err)
	}
	os.Stdout.Write(res.Stdout)
	os.Stderr.Write(res.Stderr)
	if res.Incomplete {
		fmt.Fprintln(os.Stderr, "(output cut at the deployment's cap)")
	}
	if res.ExitCode != 0 {
		return fmt.Errorf("command exited with %d", res.ExitCode)
	}

	if keep {
		fmt.Println("left running:", box.ID())
	}
	return nil
}
