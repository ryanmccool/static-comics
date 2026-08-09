package version

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/metafates/gache"
	"github.com/ryanmccool/static-comics/filesystem"
	"github.com/ryanmccool/static-comics/util"
	"github.com/ryanmccool/static-comics/where"
	"net/http"
	"path/filepath"
	"time"
)

var latestReleaseURL = "https://api.github.com/repos/ryanmccool/static-comics/releases/latest"

var versionCacher = gache.New[string](&gache.Options{
	Path:       filepath.Join(where.Cache(), "version.json"),
	Lifetime:   time.Hour * 24 * 2,
	FileSystem: &filesystem.GacheFs{},
})

var versionHTTPClient = http.DefaultClient

// Latest returns the latest version of Static Comics.
// It will fetch the latest version from the GitHub API. An empty version and
// nil error means that no release has been published yet.
func Latest() (version string, err error) {
	ver, expired, err := versionCacher.Get()
	if err != nil {
		return "", err
	}

	if !expired && ver != "" {
		return ver, nil
	}

	resp, err := versionHTTPClient.Get(latestReleaseURL)
	if err != nil {
		return
	}

	defer util.Ignore(resp.Body.Close)
	if resp.StatusCode == http.StatusNotFound {
		// GitHub returns 404 until the first release is published. That is a
		// valid initial state, not a failed version lookup.
		return "", nil
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("latest release request failed: %s", resp.Status)
	}

	var release struct {
		TagName string `json:"tag_name"`
	}

	err = json.NewDecoder(resp.Body).Decode(&release)
	if err != nil {
		return
	}

	// Remove the v from the tag name.
	if release.TagName == "" {
		err = errors.New("empty tag name")
		return
	}
	if release.TagName[0] != 'v' {
		err = fmt.Errorf("invalid release tag %q", release.TagName)
		return
	}

	version = release.TagName[1:]
	_ = versionCacher.Set(version)
	return
}
