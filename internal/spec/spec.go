// Package spec provides spec file generation for use with carapace-bin
package spec

import (
	"github.com/carapace-sh/carapace/internal/pflagfork"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"
)

// Spec generates the spec file.
func Spec(cmd *cobra.Command) string {
	m, _ := yaml.Marshal(command(cmd))
	return "# yaml-language-server: $schema=https://carapace.sh/schemas/command.json\n" + string(m)
}

func command(cmd *cobra.Command) Command {
	c := Command{
		Name:            cmd.Use,
		Description:     cmd.Short,
		Aliases:         cmd.Aliases,
		Group:           cmd.GroupID,
		Hidden:          cmd.Hidden,
		Flags:           make(map[string]string),
		PersistentFlags: make(map[string]string),
		Commands:        make([]Command, 0),
	}

	// TODO mutually exclusive flags

	// TODO populate Completion field with action metadata.
	//
	// The Completion struct (Flag, Positional, PositionalAny, Dash, DashAny) is
	// currently always empty because completion Actions are opaque closures:
	//
	// 1. Actions store their logic as a CompletionCallback function. There is no
	//    way to inspect whether an Action was created by ActionExecCommand,
	//    ActionValues, ActionCallback, etc. without invoking it.
	//
	// 2. Even if Actions carried type metadata, this package (internal/spec)
	//    cannot import the parent carapace package (circular dependency), so it
	//    has no access to the carapace.storage that maps cobra commands to their
	//    registered Actions.
	//
	// To fix this, the Action type needs an exported metadata field (e.g.
	// Action.Meta()) describing the action type and parameters, and the spec
	// generator needs a way to receive the action map without a circular import
	// (e.g. via a callback parameter or an intermediate package).

	cmd.LocalFlags().VisitAll(func(flag *pflag.Flag) {
		if cmd.PersistentFlags().Lookup(flag.Name) != nil {
			return
		}

		f := pflagfork.Flag{Flag: flag}
		c.Flags[f.Definition()] = f.Usage

	})

	cmd.PersistentFlags().VisitAll(func(flag *pflag.Flag) {
		f := pflagfork.Flag{Flag: flag}
		c.PersistentFlags[f.Definition()] = f.Usage

	})

	for _, subcmd := range cmd.Commands() {
		if subcmd.Name() != "_carapace" && subcmd.Deprecated == "" {
			c.Commands = append(c.Commands, command(subcmd))
		}
	}

	return c
}
