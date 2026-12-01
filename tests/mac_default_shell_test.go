//go:build darwin

package main

import (
	"os"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/core/v2/logger"
	"github.com/gruntwork-io/terratest/modules/core/v2/shell"
	"github.com/stretchr/testify/require"
)

func getDefaultShell(t *testing.T) string {
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	userShell := shell.RunCommandContextAndGetOutput(t, t.Context(), &shell.Command{
		Command: "dscl",
		Args:    []string{".", "-read", home, "UserShell"},
		Logger:  logger.New(logger.TestingT),
	})
	return strings.TrimSpace(strings.Split(userShell, ":")[1])
}
