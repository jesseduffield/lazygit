package git_commands

import (
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
)

func TestCommitGraphExists(t *testing.T) {
	scenarios := []struct {
		testName string
		files    map[string]string
		expected bool
	}{
		{
			testName: "no commit-graph",
			files:    map[string]string{"/repo/.git/objects/info/packs": ""},
			expected: false,
		},
		{
			testName: "commit-graph file",
			files:    map[string]string{"/repo/.git/objects/info/commit-graph": ""},
			expected: true,
		},
		{
			testName: "split commit-graph",
			files:    map[string]string{"/repo/.git/objects/info/commit-graphs/commit-graph-chain": ""},
			expected: true,
		},
		{
			testName: "commit-graph in an alternate object directory with an absolute path",
			files: map[string]string{
				"/repo/.git/objects/info/alternates":    "# a comment\n\n/other/.git/objects\n",
				"/other/.git/objects/info/commit-graph": "",
			},
			expected: true,
		},
		{
			testName: "commit-graph in an alternate object directory with a relative path",
			files: map[string]string{
				"/repo/.git/objects/info/alternates":                        "../../../other/.git/objects\r\n",
				"/other/.git/objects/info/commit-graphs/commit-graph-chain": "",
			},
			expected: true,
		},
		{
			testName: "alternate object directory without a commit-graph",
			files: map[string]string{
				"/repo/.git/objects/info/alternates": "/other/.git/objects\n",
				"/other/.git/objects/info/packs":     "",
			},
			expected: false,
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			fs := afero.NewMemMapFs()
			for path, content := range s.files {
				assert.NoError(t, afero.WriteFile(fs, path, []byte(content), 0o600))
			}

			instance := NewCommitGraphCommands(buildGitCommon(commonDeps{
				fs:        fs,
				repoPaths: MockRepoPaths("/repo"),
			}))

			assert.Equal(t, s.expected, instance.Exists())
		})
	}
}
