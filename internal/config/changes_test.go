package config

import (
	"errors"
	"os"
	"testing"

	fwconfig "github.com/he11ah0und/config"
)

func TestSaveChangesWriteFailureLeavesValuesUnchanged(t *testing.T) {
	sheet := fwconfig.NewSheet(fwconfig.SheetOptions{})
	limit := sheet.Register([]string{"log", "limit"}, fwconfig.TypeInt, 1)
	cfg := &AppConfig{Sheet: sheet}
	err := cfg.SaveChanges([]fwconfig.Change{{Path: []string{"log", "limit"}, Value: 4}})
	if !errors.Is(err, os.ErrInvalid) {
		t.Fatalf("SaveChanges error = %v", err)
	}
	if got := limit.Int(); got != 1 {
		t.Fatalf("failed save changed limit to %d", got)
	}
}
