package app

import (
	"testing"

	"sing-box-ez/internal/core"
)

func TestNewResolvesAutoCoreSource(t *testing.T) {
	app, err := New([]string{"--data-dir", t.TempDir()}, nil)
	if err != nil {
		t.Fatal(err)
	}
	mode := app.Controller.Config().MustGet("core", "source", "mode").String()
	if mode != core.CoreSourceOfficial && mode != core.CoreSourceSystem {
		t.Fatalf("resolved core source mode = %q", mode)
	}
}
