package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRuncRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	for _, id := range []string{"../escape", "..", "abc/123", "abc-123"} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			tmpdir := t.TempDir()
			root := filepath.Join(tmpdir, "root")
			require.NoError(t, os.Mkdir(root, 0o700))

			w := &runcExecutor{root: root, running: make(map[string]chan error)}
			_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
			require.ErrorContains(t, err, "invalid container id")
			require.Empty(t, w.running)

			_, err = os.Stat(filepath.Join(tmpdir, "escape"))
			require.ErrorIs(t, err, os.ErrNotExist)
		})
	}
}
