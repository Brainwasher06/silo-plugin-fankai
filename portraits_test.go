package main

import (
	"encoding/base64"
	"image/jpeg"
	"strings"
	"testing"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
)

func TestTeamPortraitResolution(t *testing.T) {
	p := &provider{}
	got, err := p.ResolveImageURLs(t.Context(), &pluginv1.ResolveImageURLsRequest{
		Paths: []string{"team-portrait", "another-image"},
	})
	if err != nil {
		t.Fatal(err)
	}
	img := got.Urls["team-portrait"]
	data, ok := strings.CutPrefix(img, "data:image/jpeg;base64,")
	if !ok || len(got.Urls) != 1 {
		t.Fatal("only the bundled JPEG portrait should resolve")
	}
	config, err := jpeg.DecodeConfig(base64.NewDecoder(base64.StdEncoding, strings.NewReader(data)))
	if err != nil {
		t.Fatal(err)
	}
	if config.Width*3 != config.Height*2 {
		t.Fatalf("expected a 2:3 portrait, got %dx%d", config.Width, config.Height)
	}
}
