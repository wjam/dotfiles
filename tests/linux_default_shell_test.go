//go:build linux

package main

import (
	"os"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/core/v2/logger"
	"github.com/gruntwork-io/terratest/modules/core/v2/shell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getDefaultShell(t *testing.T) string {
	user := shell.RunCommandContextAndGetOutput(t, t.Context(), &shell.Command{
		Command: "whoami",
		Logger:  logger.New(logger.TestingT),
	})

	content, err := os.ReadFile("/etc/passwd")
	require.NoError(t, err)

	var userShells []string
	for line := range strings.SplitSeq(string(content), "\n") {
		parts := strings.Split(line, ":")
		if parts[0] != user {
			continue
		}

		userShells = append(userShells, parts[len(parts)-1])
	}

	assert.Len(t, userShells, 1)

	return userShells[0]
}
