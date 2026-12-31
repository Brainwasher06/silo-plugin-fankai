package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtime"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

const apiOrigin = "https://metadata.fankai.fr"

// Wiki logo credits use the bundled portrait so Silo does not need to
// reach the original image host.
const teamAvatar = "fankai://team-portrait"

const kaiID = "53"

//go:embed manifest.json
var manifestJSON []byte

type provider struct {
	pluginv1.UnimplementedMetadataProviderServer
	pluginv1.UnimplementedImageResolverServer
	client         *http.Client
	baseURL        string
	catalogMu      sync.Mutex
	catalog        []show
	catalogExpires time.Time
}

type artwork struct {
	Poster string `json:"poster"`
	Fanart string `json:"fanart"`
	Logo   string `json:"logo"`
	Banner string `json:"banner"`
	Thumb  string `json:"thumb"`
}

type show struct {
	ID        int     `json:"id"`
	Title     string  `json:"title"`
	ShowTitle string  `json:"show_title"`
	PlexTitle string  `json:"title_for_plex"`
	Year      int32   `json:"year"`
	Plot      string  `json:"plot"`
	Premiered string  `json:"premiered"`
	Genres    string  `json:"genres"`
	Studio    string  `json:"studio"`
	Images    artwork `json:"images"`
}

type season struct {
	ID        int     `json:"id"`
	Number    int32   `json:"season_number"`
	Title     string  `json:"title"`
	Plot      string  `json:"plot"`
	Premiered string  `json:"premiered"`
	Images    artwork `json:"images"`
}

type actor struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	ThumbURL   string `json:"thumb_url"`
	ProfileURL string `json:"profile_url"`
}

type episode struct {
	ID       int    `json:"id"`
	Number   int32  `json:"episode_number"`
	Title    string `json:"title"`
	Plot     string `json:"plot"`
	Aired    string `json:"aired"`
	Duration int32  `json:"duration"`
	Still    string `json:"thumb_image"`
}

func main() {
	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(req *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	p := &provider{client: client, baseURL: apiOrigin}
	runtime.ServeManifestWithOptions(manifestJSON, "", runtime.CapabilityServers{MetadataProvider: p, ImageResolver: p})
}

func (p *provider) request(ctx context.Context, route string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+route, nil)
	if err != nil {
		return status.Error(codes.Internal, "invalid FanKai route")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Silo FanKai Metadata")
	res, err := p.client.Do(req)
	if err != nil {
		return status.Errorf(codes.Unavailable, "FanKai request: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return status.Errorf(codes.NotFound, "FanKai has no metadata at %s", route)
	}
	if res.StatusCode != http.StatusOK {
		return status.Errorf(codes.Unavailable, "FanKai returned HTTP %d for %s", res.StatusCode, route)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(dst); err != nil {
		return status.Errorf(codes.DataLoss, "FanKai returned invalid metadata: %v", err)
	}
	return nil
}

func seriesID(explicit string, ids *structpb.Struct) string {
	if explicit == "" {
		explicit = ids.GetFields()["fankai"].GetStringValue()
	}
	if value, err := strconv.Atoi(explicit); err == nil && value > 0 && strconv.Itoa(value) == explicit {
		return explicit
	}
	return ""
}

func providerIDs(id string) *structpb.Struct {
	return &structpb.Struct{Fields: map[string]*structpb.Value{"fankai": structpb.NewStringValue(id)}}
}

func (p *provider) getShow(ctx context.Context, id string) (show, error) {
	var item show
	err := p.request(ctx, "/series/"+id, &item)
	if err == nil && (strconv.Itoa(item.ID) != id || strings.TrimSpace(item.Title) == "") {
		err = status.Error(codes.DataLoss, "FanKai returned an invalid series record")
	}
	return item, err
}

func (p *provider) seasons(ctx context.Context, id string) ([]season, error) {
	var result struct {
		Seasons []season `json:"seasons"`
	}
	if err := p.request(ctx, "/series/"+id+"/seasons", &result); err != nil {
		return nil, err
	}
	seasons := result.Seasons[:0]
	for _, season := range result.Seasons {
		// The user library groups the official films with Yabai.
		if season.Number == 0 && id == kaiID {
			continue
		}
		seasons = append(seasons, season)
	}
	return seasons, nil
}

func (p *provider) Search(ctx context.Context, req *pluginv1.SearchMetadataRequest) (*pluginv1.SearchMetadataResponse, error) {
	empty := &pluginv1.SearchMetadataResponse{}
	if req.GetItemType() != "series" {
		return empty, nil
	}
	item, err := p.matchSeries(ctx, req.GetQuery(), req.GetYear(), seriesID("", req.GetProviderIds()))
	if err != nil {
		return nil, err
	}
	if item.ID == 0 {
		return empty, nil
	}
	id := strconv.Itoa(item.ID)
	return &pluginv1.SearchMetadataResponse{Results: []*pluginv1.ProviderSearchResult{{
		ProviderId: id, ProviderIds: providerIDs(id), ItemType: "series", Title: item.Title,
		Year: item.Year, Overview: item.Plot, ImageUrl: item.Images.Poster, TitleLanguage: "fr",
	}}}, nil
}

func (p *provider) credits(ctx context.Context, id string) ([]*pluginv1.PersonRecord, error) {
	var payload struct {
		Actors []actor `json:"actors"`
	}
	if err := p.request(ctx, "/series/"+id+"/actors", &payload); err != nil {
		return nil, err
	}
	sort.SliceStable(payload.Actors, func(i, j int) bool {
		left, right := editorRank(payload.Actors[i].Role), editorRank(payload.Actors[j].Role)
		return left < right
	})
	people := make([]*pluginv1.PersonRecord, 0, len(payload.Actors))
	for _, a := range payload.Actors {
		if strings.TrimSpace(a.Name) == "" {
			continue
		}
		people = append(people, &pluginv1.PersonRecord{
			Name: a.Name, Kind: "actor", Character: a.Role, SortOrder: int32(len(people)),
			TmdbId: tmdbPersonID(a.ProfileURL), PhotoPath: creditPhoto(a.ThumbURL),
		})
	}
	return people, nil
}

func editorRank(role string) int {
	if value, ok := strings.CutPrefix(role, "Kaïeur "); ok {
		if rank, err := strconv.Atoi(value); err == nil && rank > 0 && rank < 1000 {
			return rank
		}
	}
	return 1000
}

func creditPhoto(raw string) string {
	image, err := url.Parse(raw)
	if err != nil || image.Scheme != "https" || image.User != nil {
		return ""
	}
	switch image.Host {
	case "image.tmdb.org", "metadata.fankai.fr":
		return raw
	case "static.wikia.nocookie.net":
		if strings.HasPrefix(image.Path, "/fan-kai/images/e/e6/Site-logo.png/") {
			return teamAvatar
		}
	}
	return ""
}

func tmdbPersonID(raw string) string {
	profile, err := url.Parse(raw)
	if err != nil || profile.Scheme != "https" || profile.Host != "www.themoviedb.org" || profile.User != nil {
		return ""
	}
	id, ok := strings.CutPrefix(profile.Path, "/person/")
	if !ok {
		return ""
	}
	if value, err := strconv.ParseUint(id, 10, 64); err == nil && value > 0 {
		return id
	}
	return ""
}

func (p *provider) GetMetadata(ctx context.Context, req *pluginv1.GetMetadataRequest) (*pluginv1.GetMetadataResponse, error) {
	id := seriesID(req.GetProviderId(), req.GetProviderIds())
	if id == "" || req.GetItemType() != "series" {
		return &pluginv1.GetMetadataResponse{}, nil
	}
	item, err := p.getShow(ctx, id)
	if status.Code(err) == codes.NotFound {
		return &pluginv1.GetMetadataResponse{}, nil
	}
	if err != nil {
		return nil, err
	}
	people, err := p.credits(ctx, id)
	if err != nil {
		return nil, err
	}
	var studios []string
	if item.Studio != "" {
		studios = []string{item.Studio}
	}
	return &pluginv1.GetMetadataResponse{Item: &pluginv1.MetadataItem{
		ProviderId: id, ProviderIds: providerIDs(id), ItemType: "series", Title: item.Title,
		Year: item.Year, Overview: item.Plot, Genres: strings.FieldsFunc(item.Genres, func(r rune) bool { return r == ',' }), Studios: studios, FirstAirDate: item.Premiered,
		PosterPath: item.Images.Poster, BackdropPath: item.Images.Fanart, LogoPath: item.Images.Logo, People: people,
		TitleLanguage: "fr", OverviewLanguage: "fr",
	}}, nil
}

func (p *provider) GetSeasons(ctx context.Context, req *pluginv1.GetSeasonsRequest) (*pluginv1.GetSeasonsResponse, error) {
	result := &pluginv1.GetSeasonsResponse{}
	id := seriesID(req.GetSeriesProviderId(), req.GetProviderIds())
	if id == "" {
		return result, nil
	}
	seasons, err := p.seasons(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, s := range seasons {
		key := strconv.Itoa(s.ID)
		result.Seasons = append(result.Seasons, &pluginv1.SeasonRecord{
			ProviderId: key, ProviderIds: providerIDs(key), SeasonNumber: s.Number, Title: s.Title, Overview: s.Plot,
			AirDate: s.Premiered, PosterPath: s.Images.Poster, BackdropPath: s.Images.Fanart, TitleLanguage: "fr", OverviewLanguage: "fr",
		})
	}
	return result, nil
}

func (p *provider) GetEpisodes(ctx context.Context, req *pluginv1.GetEpisodesRequest) (*pluginv1.GetEpisodesResponse, error) {
	result := &pluginv1.GetEpisodesResponse{}
	id := seriesID(req.GetSeriesProviderId(), req.GetProviderIds())
	if id == "" {
		return result, nil
	}
	seasons, err := p.seasons(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, s := range seasons {
		if s.Number != req.GetSeasonNumber() {
			continue
		}
		var payload struct {
			Episodes []episode `json:"episodes"`
		}
		if err := p.request(ctx, fmt.Sprintf("/seasons/%d/episodes", s.ID), &payload); err != nil {
			return nil, err
		}
		for _, e := range payload.Episodes {
			key := strconv.Itoa(e.ID)
			result.Episodes = append(result.Episodes, &pluginv1.EpisodeRecord{
				ProviderId: key, ProviderIds: providerIDs(key), SeasonNumber: s.Number, EpisodeNumber: e.Number,
				Title: e.Title, Overview: e.Plot, AirDate: e.Aired, Runtime: (e.Duration + 30) / 60, StillPath: e.Still,
				TitleLanguage: "fr", OverviewLanguage: "fr",
			})
		}
		break
	}
	return result, nil
}

func (p *provider) GetImages(ctx context.Context, req *pluginv1.GetImagesRequest) (*pluginv1.GetImagesResponse, error) {
	result := &pluginv1.GetImagesResponse{}
	id := seriesID(req.GetProviderId(), req.GetProviderIds())
	if id == "" || (req.GetItemType() != "" && req.GetItemType() != "series") {
		return result, nil
	}
	add := func(a artwork, seasonNumber *int32) {
		for _, image := range []struct{ kind, url string }{
			{"poster", a.Poster}, {"backdrop", a.Fanart}, {"logo", a.Logo}, {"banner", a.Banner},
		} {
			if image.url != "" {
				result.Images = append(result.Images, &pluginv1.ImageRecord{Kind: image.kind, Url: image.url, SeasonNumber: seasonNumber})
			}
		}
	}
	if req.SeasonNumber == nil {
		item, err := p.getShow(ctx, id)
		if err != nil {
			return nil, err
		}
		add(item.Images, nil)
		// A FanKai backdrop can fill the series thumbnail when the catalog has
		// no separate thumbnail for that edition.
		thumb := item.Images.Thumb
		if thumb == "" {
			thumb = item.Images.Fanart
		}
		if thumb != "" {
			result.Images = append(result.Images, &pluginv1.ImageRecord{Kind: "thumb", Url: thumb})
		}
		return result, nil
	}
	seasons, err := p.seasons(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, s := range seasons {
		if s.Number == req.GetSeasonNumber() {
			add(s.Images, req.SeasonNumber)
			break
		}
	}
	return result, nil
}
