package store

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
)

func TestComputerPreferenceMigration(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "prefs.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	p, err := db.ComputerPreferences(ctx)
	if err != nil || len(p.Allowed) != 0 || len(p.Applications) != 0 {
		t.Fatal("fresh settings granted access", err, p)
	}
	for _, tc := range []struct {
		raw  string
		want map[string]bool
	}{
		{`{"editor":true,"chrome":false,"disableWord":true,"disableCalculator":false,"disablePaint":true,"disableExplorer":false,"applications":{"/old.app":"old"},"autoCodex":true}`,
			map[string]bool{"editor": true, "notepad": true, "chrome": false, "word": false, "calculator": true, "paint": false, "explorer": true}},
		{`{"chrome":true}`, map[string]bool{"chrome": true, "editor": false, "notepad": false}},
		{`{"allowed":{},"editor":true,"disableWord":false}`, map[string]bool{}},
	} {
		if _, err = db.db.ExecContext(ctx, "INSERT OR REPLACE INTO app_settings(key,value_json) VALUES('computer.preferences',?)", tc.raw); err != nil {
			t.Fatal(err)
		}
		p, err = db.ComputerPreferences(ctx)
		if err != nil || !reflect.DeepEqual(p.Allowed, tc.want) {
			t.Fatal(tc.raw, err, p)
		}
		if p.Allowed["editor"] && (p.Applications["/old.app"] != "old" || !p.AutoCodex) {
			t.Fatal("lost existing preferences")
		}
		if err = db.SaveComputerPreferences(ctx, p); err != nil {
			t.Fatal(err)
		}
		again, err := db.ComputerPreferences(ctx)
		if err != nil || !reflect.DeepEqual(again, p) {
			t.Fatal("unstable migration", err, again)
		}
	}
}
