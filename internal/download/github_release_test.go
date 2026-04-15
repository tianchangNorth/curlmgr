package download

import "testing"

func TestSelectAssetUsesPattern(t *testing.T) {
	asset, err := SelectAsset([]ReleaseAsset{
		{Name: "tool-linux-amd64.tar.gz", URL: "linux"},
		{Name: "tool-darwin-arm64.tar.gz", URL: "darwin"},
	}, "darwin", "arm64", "*darwin-arm64*")
	if err != nil {
		t.Fatal(err)
	}
	if asset.URL != "darwin" {
		t.Fatalf("unexpected asset: %+v", asset)
	}
}

func TestSelectAssetFiltersSidecars(t *testing.T) {
	asset, err := SelectAsset([]ReleaseAsset{
		{Name: "tool-darwin-arm64.tar.gz.sha256", URL: "checksum"},
		{Name: "tool-darwin-arm64.tar.gz", URL: "archive"},
	}, "darwin", "arm64")
	if err != nil {
		t.Fatal(err)
	}
	if asset.URL != "archive" {
		t.Fatalf("unexpected asset: %+v", asset)
	}
}

func TestSelectAssetRejectsOnlySidecars(t *testing.T) {
	if _, err := SelectAsset([]ReleaseAsset{
		{Name: "tool-darwin-arm64.tar.gz.sha256", URL: "checksum"},
	}, "darwin", "arm64"); err == nil {
		t.Fatal("expected sidecar-only release to fail")
	}
}
