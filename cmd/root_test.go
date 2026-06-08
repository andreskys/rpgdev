package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestRootCommand_HelpShownWithoutArgs(t *testing.T) {
	// 複製一份 rootCmd，避免污染全域狀態
	c := &cobra.Command{}
	*c = *rootCmd

	buf := new(bytes.Buffer)
	c.SetOut(buf)
	c.SetErr(buf)
	c.SetArgs([]string{})

	if err := c.Execute(); err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	out := buf.String()

	// 幫助輸出通常會包含 Usage 標頭
	if !strings.Contains(out, "Usage:") {
		t.Fatalf("expected help output with Usage:, got: %s", out)
	}
}
