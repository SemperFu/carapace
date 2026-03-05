// Package spec provides spec file generation for use with carapace-bin
package spec

import (
	"strings"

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

	c.ExclusiveFlags = exclusiveFlags(cmd)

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

// exclusiveFlags extracts mutually exclusive flag groups from cobra annotations.
func exclusiveFlags(cmd *cobra.Command) [][]string {
	seen := make(map[string]bool)
	var groups [][]string

	cmd.Flags().VisitAll(func(flag *pflag.Flag) {
		if annotations, ok := flag.Annotations["cobra_annotation_mutually_exclusive"]; ok {
			for _, group := range annotations {
				if !seen[group] {
					seen[group] = true
					groups = append(groups, strings.Fields(group))
				}
			}
		}
	})

	return groups
}
