package screenai

import (
	"context"
	"os"
	"testing"
)

func TestCapture(t *testing.T) {
	for _, tc := range []struct {
		name string
		size int
		want string
		fail bool
	}{
		{"cancel", 0, "", false},
		{"selection", 3, "YWJj", false},
		{"over limit", (10 << 20) + 1, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var path string
			got, err := capture(t.Context(), func(_ context.Context, p string) error {
				path = p
				if tc.size == 0 {
					return nil
				}
				if err := os.WriteFile(p, []byte("abc"), 0600); err != nil {
					return err
				}
				return os.Truncate(p, int64(tc.size))
			})
			if (err != nil) != tc.fail || got != tc.want {
				t.Fatalf("got %d encoded bytes, error %v", len(got), err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("selection not removed")
			}
		})
	}
}
