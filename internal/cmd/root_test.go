package cmd

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func setupRepoSubdirectory(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	repo, err := gogit.PlainInit(root, false)
	require.NoError(t, err)
	wt, err := repo.Worktree()
	require.NoError(t, err)
	_, err = wt.Commit("feat: initial commit", &gogit.CommitOptions{
		Author:            &object.Signature{Name: "tagbot", Email: "tagbot@example.com", When: time.Now()},
		AllowEmptyCommits: true,
	})
	require.NoError(t, err)

	subdir := filepath.Join(root, "src", "app")
	require.NoError(t, os.MkdirAll(subdir, 0755))
	t.Chdir(subdir)
	t.Setenv("AUTH_METHOD", "token")
	t.Setenv("AUTH_TOKEN", "test")
	t.Setenv("MONOREPO_CONFIG_PATH", "")
	t.Cleanup(viper.Reset)
	return root
}

func TestRunFromSubdirectory(t *testing.T) {
	t.Run("default config at repository root", func(t *testing.T) {
		root := setupRepoSubdirectory(t)
		config := []byte("components:\n  app:\n    change-set-globs: ['src/app/*']\n")
		require.NoError(t, os.WriteFile(filepath.Join(root, ".tagbot.yaml"), config, 0644))
		cmd := Root()
		cmd.SetArgs([]string{"--dry-run", "--monorepo"})
		require.NoError(t, cmd.Execute())
	})

	t.Run("explicit config relative to current directory", func(t *testing.T) {
		setupRepoSubdirectory(t)
		require.NoError(t, os.WriteFile(".tagbot.yaml", []byte("components: {}\n"), 0644))
		cmd := Root()
		cmd.SetArgs([]string{"--dry-run", "--monorepo", "--monorepo-config-path", "./.tagbot.yaml"})
		require.NoError(t, cmd.Execute())
	})

	t.Run("commit message relative to current directory", func(t *testing.T) {
		setupRepoSubdirectory(t)
		require.NoError(t, os.WriteFile("message", []byte("fix: example"), 0644))
		cmd := Root()
		cmd.SetArgs([]string{"commit-msg", "message"})
		require.NoError(t, cmd.Execute())
	})
}
