package updates

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

const repository = "cellae-studio/fluxus"
const releasesURL = "https://github.com/" + repository + "/releases"
const maxArtifactBytes int64 = 512 << 20

var stableVersion = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

type verifiedProvider struct{ source updater.Provider }

func (p *verifiedProvider) Name() string { return p.source.Name() }
func assetName(version, platform, arch string) string {
	extension := ".zip"
	if platform == "linux" {
		extension = ".tar.gz"
	}
	return "fluxus-v" + version + "-" + platform + "-" + arch + extension
}
func platformAsset(req updater.CheckRequest, assets []github.ReleaseAsset) int {
	found := -1
	for i, asset := range assets {
		prefix := "fluxus-v"
		suffix := "-" + req.Platform + "-" + req.Arch + ".zip"
		if req.Platform == "linux" {
			suffix = "-" + req.Platform + "-" + req.Arch + ".tar.gz"
		}
		if !strings.HasPrefix(asset.Name, prefix) || !strings.HasSuffix(asset.Name, suffix) {
			continue
		}
		version := strings.TrimSuffix(strings.TrimPrefix(asset.Name, prefix), suffix)
		if !stableVersion.MatchString(version) {
			continue
		}
		if found >= 0 {
			return -1
		}
		found = i
	}
	return found
}
func (p *verifiedProvider) Check(ctx context.Context, req updater.CheckRequest) (*updater.Release, error) {
	rel, err := p.source.Check(ctx, req)
	if err != nil || rel == nil {
		return rel, err
	}
	if !stableVersion.MatchString(rel.Version) || rel.Channel != "stable" || rel.Artifact.Filename != assetName(rel.Version, req.Platform, req.Arch) {
		return nil, errors.New("release has no supported stable package for this platform")
	}
	if rel.Artifact.Size <= 0 || rel.Artifact.Size > maxArtifactBytes {
		return nil, errors.New("update package exceeds the 512 MB limit")
	}
	if rel.Verification == nil || rel.Verification.DigestAlgo != "sha256" || len(rel.Verification.Digest) != 32 {
		return nil, errors.New("release is missing a valid SHA256SUMS entry; automatic installation is unavailable")
	}
	address, _ := rel.Metadata["github.asset.url"].(string)
	expected := releasesURL + "/download/v" + rel.Version + "/" + rel.Artifact.Filename
	if address != expected {
		return nil, errors.New("update package is not hosted in the Fluxus release repository")
	}
	if len(rel.Notes) > 128<<10 {
		rel.Notes = string([]rune(rel.Notes)[:min(len([]rune(rel.Notes)), 32000)])
	}
	return rel, nil
}

type boundedWriter struct {
	writer    io.Writer
	remaining int64
}

func (w *boundedWriter) Write(data []byte) (int, error) {
	if int64(len(data)) > w.remaining {
		return 0, errors.New("update download exceeds the declared package size")
	}
	n, err := w.writer.Write(data)
	w.remaining -= int64(n)
	return n, err
}
func (p *verifiedProvider) Download(ctx context.Context, rel *updater.Release, dst io.Writer, progress func(int64, int64)) error {
	if rel == nil || rel.Artifact.Size <= 0 || rel.Artifact.Size > maxArtifactBytes {
		return errors.New("invalid update package size")
	}
	writer := &boundedWriter{writer: dst, remaining: rel.Artifact.Size}
	if err := p.source.Download(ctx, rel, writer, progress); err != nil {
		return err
	}
	if writer.remaining != 0 {
		return errors.New("update download is incomplete")
	}
	return nil
}
func newProvider(client *http.Client) (updater.Provider, error) {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Minute, Transport: apiBoundTransport{base: http.DefaultTransport}, CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 || req.URL.Scheme != "https" || req.URL.User != nil {
				return fmt.Errorf("unsupported update redirect")
			}
			return nil
		}}
	}
	source, err := github.New(github.Config{Repository: repository, ChecksumAsset: "SHA256SUMS", AssetMatcher: platformAsset, HTTPClient: client})
	if err != nil {
		return nil, err
	}
	return &verifiedProvider{source: source}, nil
}

type apiBoundTransport struct{ base http.RoundTripper }

func (t apiBoundTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	response, err := t.base.RoundTrip(req)
	if err == nil && req.URL.Host == "api.github.com" {
		response.Body = &limitedBody{Reader: io.LimitReader(response.Body, 2<<20), Closer: response.Body}
	}
	return response, err
}

type limitedBody struct {
	io.Reader
	io.Closer
}
