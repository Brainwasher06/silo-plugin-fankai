package main

import (
	"context"
	_ "embed"
	"encoding/base64"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
)

//go:embed assets/fankai-portrait-card.jpg
var portraitJPEG []byte

var portraitDataURL = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(portraitJPEG)

func resolvePortrait(path string) string {
	switch path {
	case "team-portrait", teamAvatar:
		return portraitDataURL
	default:
		return ""
	}
}

func (p *provider) ResolveImageURL(_ context.Context, req *pluginv1.ResolveImageURLRequest) (*pluginv1.ResolveImageURLResponse, error) {
	return &pluginv1.ResolveImageURLResponse{Url: resolvePortrait(req.GetPath())}, nil
}

func (p *provider) ResolveImageURLs(_ context.Context, req *pluginv1.ResolveImageURLsRequest) (*pluginv1.ResolveImageURLsResponse, error) {
	response := &pluginv1.ResolveImageURLsResponse{Urls: make(map[string]string)}
	for _, path := range req.GetPaths() {
		if image := resolvePortrait(path); image != "" {
			response.Urls[path] = image
		}
	}
	return response, nil
}
