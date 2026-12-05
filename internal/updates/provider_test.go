package updates

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type updateTransport func(*http.Request) (*http.Response, error)

func (f updateTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestGitHubChecksRequireExactPlatformPackageAndChecksum(t *testing.T) {
	data := []byte("package fixture")
	sum := sha256.Sum256(data)
	filename := assetName("0.3.0", "darwin", "arm64")
	download := releasesURL + "/download/v0.3.0/" + filename
	for _, scenario := range []string{"valid", "no-checksum", "wrong-name", "foreign-url", "bad-digest", "prerelease", "oversize"} {
		t.Run(scenario, func(t *testing.T) {
			name := filename
			address := download
			if scenario == "wrong-name" {
				name = "fluxus-v0.3.0-darwin-amd64.zip"
			}
			if scenario == "foreign-url" {
				address = "https://example.com/payload.zip"
			}
			size := int64(len(data))
			if scenario == "oversize" {
				size = maxArtifactBytes + 1
			}
			assets := []map[string]any{{"name": name, "size": size, "browser_download_url": address}}
			if scenario != "no-checksum" {
				assets = append(assets, map[string]any{"name": "SHA256SUMS", "browser_download_url": releasesURL + "/download/v0.3.0/SHA256SUMS"})
			}
			release := map[string]any{"tag_name": "v0.3.0", "name": "Fluxus", "body": "Release notes <script>inert text</script>", "assets": assets, "prerelease": scenario == "prerelease"}
			body, _ := json.Marshal(release)
			client := &http.Client{Transport: updateTransport(func(r *http.Request) (*http.Response, error) {
				response := string(body)
				if strings.HasSuffix(r.URL.Path, "SHA256SUMS") {
					digest := hex.EncodeToString(sum[:])
					if scenario == "bad-digest" {
						digest = "invalid"
					}
					response = digest + "  ./" + filename + "\n"
				} else if r.URL.String() == download {
					response = string(data)
				}
				return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(response)), Request: r}, nil
			})}
			provider, err := newProvider(client)
			if err != nil {
				t.Fatal(err)
			}
			rel, err := provider.Check(context.Background(), updater.CheckRequest{CurrentVersion: "0.2.0", Platform: "darwin", Arch: "arm64"})
			if scenario != "valid" {
				if err == nil {
					t.Fatal("invalid release accepted", scenario)
				}
				return
			}
			if err != nil || rel == nil || len(rel.Verification.Digest) != 32 {
				t.Fatal(rel, err)
			}
			var output bytes.Buffer
			if err = provider.Download(context.Background(), rel, &output, func(int64, int64) {}); err != nil || !bytes.Equal(output.Bytes(), data) {
				t.Fatal(output.String(), err)
			}
		})
	}
}
func TestChecksumMismatchIsRejectedByNativeUpdater(t *testing.T) {
	// Exercise the actual native verifier without replacing or restarting any executable.
	provider := &fixtureProvider{release: &updater.Release{Version: "0.3.0", Artifact: updater.Artifact{Filename: "fluxus.zip", Filetype: "zip", Size: 7}, Verification: &updater.Verification{DigestAlgo: "sha256", Digest: make([]byte, 32)}}}
	engine := updater.New(&testHost{})
	if err := engine.Init(updater.Config{CurrentVersion: "0.2.0", Providers: []updater.Provider{provider}, Window: updater.WindowNone}); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := engine.DownloadAndInstall(context.Background()); err == nil || !strings.Contains(strings.ToLower(err.Error()), "digest") {
		t.Fatal("tampered bytes were not rejected by verification", err)
	}
	if engine.State() != updater.StateError {
		t.Fatal(engine.State())
	}
}

type fixtureProvider struct{ release *updater.Release }

func (p *fixtureProvider) Name() string { return "fixture" }
func (p *fixtureProvider) Check(context.Context, updater.CheckRequest) (*updater.Release, error) {
	return p.release, nil
}
func (p *fixtureProvider) Download(_ context.Context, _ *updater.Release, w io.Writer, _ func(int64, int64)) error {
	_, err := w.Write([]byte("corrupt"))
	return err
}

type testHost struct{}

func (*testHost) Emit(string, ...any) bool         { return true }
func (*testHost) OnEvent(string, func(any)) func() { return func() {} }
func (*testHost) OpenWindow(updater.WindowOptions) updater.WindowHandle {
	panic("headless update opened a window")
}
func (*testHost) Quit() { panic("test must never restart") }
func TestAssetMatcherRejectsAmbiguousAndOtherArchitectures(t *testing.T) {
	request := updater.CheckRequest{Platform: "linux", Arch: "amd64"}
	assets := []github.ReleaseAsset{{Name: "fluxus-v0.3.0-linux-amd64.tar.gz"}, {Name: "fluxus-v0.3.0-linux-arm64.tar.gz"}}
	if index := platformAsset(request, assets); index != 0 {
		t.Fatal(index)
	}
	assets = append(assets, assets[0])
	if index := platformAsset(request, assets); index != -1 {
		t.Fatal("ambiguous package accepted", index)
	}
	provider, err := newProvider(&http.Client{})
	if err != nil || provider == nil {
		t.Fatal(err)
	}
	writer := &boundedWriter{writer: io.Discard, remaining: 2}
	if _, err = writer.Write([]byte("too long")); err == nil {
		t.Fatal("size limit ignored")
	}
}

// Run with FLUXUS_UPDATE_TEST_ARCHIVE set to a locally packaged release.
// This stages and verifies the real archive, but never swaps or starts it.
func TestNativeStagesPackagedRelease(t *testing.T) {
	archive := os.Getenv("FLUXUS_UPDATE_TEST_ARCHIVE")
	if archive == "" {
		t.Skip("set FLUXUS_UPDATE_TEST_ARCHIVE to exercise a packaged release")
	}
	data, err := os.ReadFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data)
	provider := &archiveProvider{data: data, release: &updater.Release{Version: "0.3.0", Artifact: updater.Artifact{Filename: "fluxus-v0.3.0-darwin-arm64.zip", Filetype: "zip", Size: int64(len(data))}, Verification: &updater.Verification{DigestAlgo: "sha256", Digest: digest[:]}}}
	engine := updater.New(&testHost{})
	if err = engine.Init(updater.Config{CurrentVersion: "0.2.0", Providers: []updater.Provider{provider}, Window: updater.WindowNone}); err != nil {
		t.Fatal(err)
	}
	if _, err = engine.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err = engine.DownloadAndInstall(context.Background()); err != nil {
		t.Fatal(err)
	}
	if engine.State() != updater.StateReady {
		t.Fatal(engine.State())
	}
	staged := engine.DownloadedPath()
	parent := filepath.Dir(staged)
	if !strings.HasPrefix(filepath.Base(parent), "wails-update-") {
		t.Fatal("unexpected stage location", staged)
	}
	t.Cleanup(func() { os.RemoveAll(parent) })
	info, err := os.Stat(filepath.Join(staged, "Contents", "MacOS", "fluxus"))
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		t.Fatal("staged bundle executable is invalid", err)
	}
}

type archiveProvider struct {
	data    []byte
	release *updater.Release
}

func (p *archiveProvider) Name() string { return "archive-fixture" }
func (p *archiveProvider) Check(context.Context, updater.CheckRequest) (*updater.Release, error) {
	return p.release, nil
}
func (p *archiveProvider) Download(_ context.Context, _ *updater.Release, w io.Writer, _ func(int64, int64)) error {
	_, err := w.Write(p.data)
	return err
}
