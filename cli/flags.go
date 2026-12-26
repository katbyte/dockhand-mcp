package cli

import (
	"errors"
	"strings"

	"github.com/katbyte/dockhand-mcp/sdk/dockhand"
	"github.com/katbyte/dockhand-mcp/tools"
	"github.com/katbyte/go-kt/clog"
	"github.com/katbyte/go-kt/mcp/registry"
	"github.com/katbyte/go-kt/mcp/server"
	"github.com/katbyte/go-kt/settings"
	"github.com/katbyte/pandorest/client"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	toolName = "dockhand-mcp"
	// envPrefix starts every environment variable the tool reads: DOCKHAND_SERVER for --server
	envPrefix = "DOCKHAND"
)

// FlagData is every setting the tool takes. The command line fills what was typed, and load the rest from the environment and the settings file.
type FlagData struct {
	Server string
	Token  string

	// Tools is which tools a session gets and Serve is how the server is reached: the settings every server shares, declared by go-kt
	Tools registry.Selection
	Serve server.Options

	// flags holds every setting, and from says where one not typed comes from
	flags *pflag.FlagSet
	from  settings.From
}

func configureFlags(root *cobra.Command) *FlagData {
	pflags := root.PersistentFlags()
	f := &FlagData{Serve: server.Options{Name: toolName, EnvPrefix: envPrefix}, flags: pflags, from: settings.From{Prefix: envPrefix, File: "." + toolName}}

	pflags.StringVarP(&f.Server, "server", "s", "", "the address the Dockhand web console answers on, e.g. http://dockhand:3000")
	pflags.StringVarP(&f.Token, "token", "t", "", "a Dockhand API token (consider exporting to DOCKHAND_TOKEN instead); leave it out for a Dockhand with its login switched off, which takes none")

	registry.Flags(pflags, &f.Tools, "groups of tools to register: all, "+strings.Join(tools.ToolsetOrder, ", ")+" (core is the default and always included), or a resource family like env")
	server.Flags(pflags, &f.Serve)
	settings.Flags(pflags, f.from)

	return f
}

// load fills every setting not typed on the command line from the environment, or else from the settings file. A command that reads a setting calls
// it first; one that reads none, as version, still runs beside a settings file that is wrong. A setting that is wrong is said alone, with no list of
// every flag after it.
func (f *FlagData) load(cmd *cobra.Command) error {
	if err := settings.Load(f.flags, f.from); err != nil {
		cmd.SilenceUsage = true

		return err
	}

	return nil
}

// NewClient builds the client for the configured Dockhand: with the token when one is given, and with none for a Dockhand that has its login switched
// off. Which of the two a server is, it says itself when asked.
func (f *FlagData) NewClient() (*dockhand.Client, error) {
	if strings.TrimSpace(f.Server) == "" {
		return nil, errors.New("no server is configured: give --server (DOCKHAND_SERVER) the address the Dockhand web console answers on, e.g. http://dockhand:3000")
	}

	// the client says what it sends and is sent to the process's log, at the level DOCKHAND_LOG sets
	return dockhand.Connect(f.Server, f.Token, client.WithLog(clog.Log))
}

// DefaultToolsets is what the binary registers when neither --toolsets nor --allow-tools is given: enough to see what the Dockhand is and what runs
// on its hosts, and the audits that look for what is wrong there, which is what the server is for; nothing that writes. Every tool's definition is
// spent from a client's context before a question is asked, so the rest is asked for with --toolsets, or --toolsets all for everything.
var DefaultToolsets = []string{"core", "audit"}

// ToolOptions maps the flags onto the tool registration options. An allow list with no --toolsets is the whole choice: it already says which tools to
// load, so the default set is not added to it. Beside --toolsets it adds its tools to the sets. A session only reads unless --enable-write says
// otherwise.
func (f *FlagData) ToolOptions() (tools.Options, error) {
	if err := f.Tools.Check(envPrefix); err != nil {
		return tools.Options{}, err
	}
	sel := f.Tools.WithDefaultSets(DefaultToolsets...)

	return tools.Options{
		EnableWrite:  sel.EnableWrite,
		EnableDelete: sel.EnableDelete,
		Ask:          sel.Ask,
		Toolsets:     sel.Toolsets,
		Allow:        sel.Allow,
		Deny:         sel.Deny,
	}, nil
}
