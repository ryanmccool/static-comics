package version

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/metafates/gache"
	"github.com/ryanmccool/static-comics/key"
	"github.com/spf13/viper"
)

func TestLatestVersionUsesDeterministicHTTPFixture(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/releases/latest" {
			t.Fatalf("request path = %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v1.2.3"}`))
	}))
	defer server.Close()

	withVersionTestDependencies(t, server.URL+"/releases/latest", server.Client())

	got, err := Latest()
	if err != nil {
		t.Fatal(err)
	}
	if got != "1.2.3" {
		t.Fatalf("Latest() = %q, want 1.2.3", got)
	}
}

func TestLatestVersionTreats404AsNoPublishedRelease(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	withVersionTestDependencies(t, server.URL, server.Client())

	got, err := Latest()
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("Latest() = %q, want no published release", got)
	}
}

func TestLatestVersionReturnsLookupError(t *testing.T) {
	withVersionTestDependencies(t, "http://127.0.0.1:1/releases/latest", &http.Client{})

	if _, err := Latest(); err == nil {
		t.Fatal("Latest() returned nil error for a failed lookup")
	}
}

func withVersionTestDependencies(t *testing.T, url string, client *http.Client) {
	t.Helper()
	originalURL := latestReleaseURL
	originalClient := versionHTTPClient
	originalCacher := versionCacher
	t.Cleanup(func() {
		latestReleaseURL = originalURL
		versionHTTPClient = originalClient
		versionCacher = originalCacher
	})
	latestReleaseURL = url
	versionHTTPClient = client
	versionCacher = gache.New[string](nil)
}

func TestLatestVersionRejectsMalformedReleaseTag(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"1.2.3"}`))
	}))
	defer server.Close()

	withVersionTestDependencies(t, server.URL, server.Client())

	if _, err := Latest(); err == nil {
		t.Fatal("Latest() accepted a malformed release tag")
	}
}

func TestNotifyIsSilentWhenNoReleaseIsPublished(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	withVersionTestDependencies(t, server.URL, server.Client())

	previousCheck := viper.Get(key.CliVersionCheck)
	viper.Set(key.CliVersionCheck, true)
	t.Cleanup(func() { viper.Set(key.CliVersionCheck, previousCheck) })

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	previousStdout := os.Stdout
	os.Stdout = writer
	Notify()
	_ = writer.Close()
	os.Stdout = previousStdout
	output, err := io.ReadAll(reader)
	_ = reader.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(output) != 0 {
		t.Fatalf("Notify() output = %q, want silence", output)
	}
}
