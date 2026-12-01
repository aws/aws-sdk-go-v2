package reflectionless

import (
	"flag"
	"os"
	"testing"
)

func TestLoadOptions(t *testing.T) {
	oldFlags, oldGoFile, oldPwd, oldLine := flag.CommandLine, os.Getenv("GOFILE"), os.Getenv("PWD"), os.Getenv("GOLINE")
	oldArgs := os.Args
	defer func() {
		flag.CommandLine = oldFlags
		os.Args = oldArgs
		_ = os.Setenv("GOFILE", oldGoFile)
		_ = os.Setenv("PWD", oldPwd)
		_ = os.Setenv("GOLINE", oldLine)
	}()
	flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"test"}
	_ = os.Setenv("GOFILE", "model.go")
	_ = os.Setenv("PWD", "/work")
	_ = os.Setenv("GOLINE", "12")
	got := LoadOptions()
	if got.Source != "model.go" || got.OutputDir != "/work" || got.Line != "12" || got.Target != "dynamodb" {
		t.Fatalf("options: %#v", got)
	}
}
