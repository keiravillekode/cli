package cli

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// TestReleaseBuildsAreUpgradable checks that every OS and architecture we
// release for is known to Upgrade, and is mapped to the name used in the
// release archives (see archives.name_template in .goreleaser.yml).
func TestReleaseBuildsAreUpgradable(t *testing.T) {
	data, err := os.ReadFile("../.goreleaser.yml")
	require.NoError(t, err)

	var config struct {
		Builds []struct {
			ID     string   `yaml:"id"`
			Goos   []string `yaml:"goos"`
			Goarch []string `yaml:"goarch"`
		} `yaml:"builds"`
	}
	require.NoError(t, yaml.Unmarshal(data, &config))

	archiveArch := func(goarch string) string {
		switch goarch {
		case "amd64":
			return "x86_64"
		case "386":
			return "i386"
		}
		return goarch
	}

	found := false
	for _, build := range config.Builds {
		if build.ID != "release-build" {
			continue
		}
		found = true
		assert.NotEmpty(t, build.Goos)
		assert.NotEmpty(t, build.Goarch)
		for _, goos := range build.Goos {
			assert.Equal(t, goos, osMap[goos], "osMap[%q]", goos)
		}
		for _, goarch := range build.Goarch {
			assert.Equal(t, archiveArch(goarch), archMap[goarch], "archMap[%q]", goarch)
		}
	}
	assert.True(t, found, "release-build not found in .goreleaser.yml")
}

func TestIsUpToDate(t *testing.T) {
	testCases := []struct {
		desc       string
		cliVersion string
		releaseTag string
		ok         bool
	}{
		{
			desc:       "It returns false for versions less than release.",
			cliVersion: "1.0.0",
			releaseTag: "v1.0.1",
			ok:         false,
		},
		{
			desc:       "It returns false for pre-release versions of release.",
			cliVersion: "1.0.1-alpha.1",
			releaseTag: "v1.0.1",
			ok:         false,
		},
		{
			desc:       "It returns true for versions equal to release.",
			cliVersion: "2.0.1",
			releaseTag: "v2.0.1",
			ok:         true,
		},
		{
			desc:       "It returns true for versions greater than release.",
			cliVersion: "2.0.2",
			releaseTag: "v2.0.1",
			ok:         true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			c := &CLI{
				Version:       tc.cliVersion,
				LatestRelease: &Release{TagName: tc.releaseTag},
			}

			ok, err := c.IsUpToDate()
			assert.NoError(t, err)
			assert.Equal(t, tc.ok, ok, tc.cliVersion)
		})
	}
}

func TestIsUpToDateWithoutRelease(t *testing.T) {
	fakeEndpoint := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Checking for the latest release should call latestReleaseURL endpoint.
		// if the code below fails to return the proper response then the URL generation logic in pkg cli has changed.
		if r.URL.Path != "/latest" {
			fmt.Fprintln(w, "")
		}
		fmt.Fprintln(w, `{"tag_name": "v2.0.0"}`)
	})
	ts := httptest.NewServer(fakeEndpoint)
	defer ts.Close()
	ReleaseURL = ts.URL

	c := &CLI{
		Version: "1.0.0",
	}

	ok, err := c.IsUpToDate()
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.NotNil(t, c.LatestRelease)
}
