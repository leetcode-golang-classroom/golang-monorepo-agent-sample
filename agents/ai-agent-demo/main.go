package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"leetcode-golang-classroom/golang-monorepo-agent-sample/services/agent_core"
)

const helpText = `ai-agent-demo

Usage:
  ai-agent-demo [message]

Options:
  -h, --help  Show this help message.
`

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ai-agent-demo", flag.ContinueOnError)
	fs.SetOutput(stderr)
	showHelp := fs.Bool("help", false, "show help")
	fs.BoolVar(showHelp, "h", false, "show help")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *showHelp {
		fmt.Fprint(stdout, helpText)
		return 0
	}

	ag := agent_core.New("demo")
	input := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if input == "" {
		reader := bufio.NewReader(stdin)
		line, err := reader.ReadString('\n')
		if err != nil && line == "" {
			fmt.Fprintln(stderr, "no input provided")
			return 1
		}
		input = line
	}

	fmt.Fprintln(stdout, ag.Respond(input))
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
