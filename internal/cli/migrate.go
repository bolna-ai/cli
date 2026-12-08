package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

// migratePackage is the npm package that does the actual work. Migration is
// implemented in TypeScript (bolna-ai/migrate) and shared with the Bolna MCP
// server, so `bolna migrate` is a thin launcher rather than a port.
const migratePackage = "@bolna/migrate"

// ExitError asks main to exit with a specific status without printing
// anything more: the child process already said what went wrong.
type ExitError struct{ Code int }

func (e *ExitError) Error() string { return fmt.Sprintf("exit status %d", e.Code) }

// newMigrateCmd runs `npx -y @bolna/migrate <args>`. Flag parsing is
// disabled so every flag (--from, --apply, --dry-run, --help, ...) reaches
// the migration tool untouched. The tool reads its own API keys from the
// environment (BOLNA_API_KEY, ELEVENLABS_API_KEY, VAPI_API_KEY, RETELL_API_KEY, ...).
func newMigrateCmd(a *appCtx) *cobra.Command {
	return &cobra.Command{
		Use:   "migrate [flags]",
		Short: "Migrate agents from ElevenLabs, Vapi, Retell, LiveKit, or Pipecat to Bolna",
		Long: "Runs the Bolna migration kit (" + migratePackage + ") via npx. It moves agents,\n" +
			"workflows, tools, knowledge bases, dispositions, and SIP trunks to Bolna and\n" +
			"writes a report of what moved cleanly and what needs review.\n\n" +
			"Every flag is passed straight through, so `bolna migrate --help` shows the\n" +
			"migration tool's own options. It defaults to a dry run; nothing is created on\n" +
			"Bolna until you pass --apply. Requires Node.js 20+ (for npx). API keys are read\n" +
			"from the environment: BOLNA_API_KEY plus ELEVENLABS_API_KEY, VAPI_API_KEY, RETELL_API_KEY, or\n" +
			"LIVEKIT_API_KEY / LIVEKIT_API_SECRET for the source platform.",
		Example: "  ELEVENLABS_API_KEY=... bolna migrate --from elevenlabs --dry-run\n" +
			"  VAPI_API_KEY=... BOLNA_API_KEY=... bolna migrate --from vapi --apply\n" +
			"  RETELL_API_KEY=... BOLNA_API_KEY=... bolna migrate --from retell --dry-run\n" +
			"  bolna migrate --from pipecat --path ./my-bot --dry-run",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			// With flag parsing off, cobra no longer handles -h/--help for us,
			// so forward it to the tool (its help is the useful one).
			return runMigrate(args, os.Stdin, os.Stdout, os.Stderr)
		},
	}
}

func runMigrate(args []string, stdin *os.File, stdout, stderr *os.File) error {
	npx, err := exec.LookPath("npx")
	if err != nil {
		return errors.New("`bolna migrate` needs Node.js 20+ (it runs " + migratePackage + " via npx), but npx was not found on your PATH.\n" +
			"Install Node from https://nodejs.org and try again.")
	}
	c := exec.Command(npx, append([]string{"-y", migratePackage}, args...)...)
	c.Stdin, c.Stdout, c.Stderr = stdin, stdout, stderr
	if err := c.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return &ExitError{Code: ee.ExitCode()}
		}
		return fmt.Errorf("could not run %s: %w", migratePackage, err)
	}
	return nil
}
