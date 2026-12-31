package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
)

func TestOnePieceEditionsAndFanKaiNumbering(t *testing.T) {
	const yabaiID = "67"
	responses := map[string]string{
		"/series":    `[{"id":53,"title":"One Piece Kaï","year":1999},{"id":67,"title":"One Piece Yabai","year":1999}]`,
		"/series/53": `{"id":53,"title":"One Piece Kaï","year":1999,"genres":"Kaï,Action"}`,
		"/series/67/actors": `{"actors":[
			{"name":"Cho","role":"Brook (voice)","profile_url":"https://www.themoviedb.org/person/560354","thumb_url":"https://image.tmdb.org/example.jpg"},
			{"name":"Johker","role":"Kaïeur 3","thumb_url":"https://static.wikia.nocookie.net/fan-kai/images/e/e6/Site-logo.png/revision/latest"},
			{"name":"Mixouille","role":"Kaïeur 1","thumb_url":"https://static.wikia.nocookie.net/fan-kai/images/e/e6/Site-logo.png/revision/latest"}]}`,
		"/series/67":            `{"id":67,"title":"One Piece Yabai","year":1999}`,
		"/series/53/seasons":    `{"seasons":[{"id":110,"season_number":0},{"id":237,"season_number":8,"title":"Punk Hazard"}]}`,
		"/series/67/seasons":    `{"seasons":[{"id":157,"season_number":0,"title":"Films Officiels"},{"id":209,"season_number":8,"title":"Punk Hazard"}]}`,
		"/seasons/237/episodes": `{"episodes":[{"id":723,"episode_number":68,"title":"Derrière le sourire"}]}`,
		"/seasons/209/episodes": `{"episodes":[
			{"id":1254,"episode_number":63,"title":"L'île bipolaire"},
			{"id":1255,"episode_number":68,"title":"Derrière le sourire","thumb_image":"https://metadata.fankai.fr/episodes/1255/image"}]}`,
		"/seasons/157/episodes": `{"episodes":[
			{"id":1013,"episode_number":1,"title":"Strong World"},
			{"id":1014,"episode_number":2,"title":"Z"},
			{"id":1012,"episode_number":3,"title":"Gold"},
			{"id":1015,"episode_number":4,"title":"Stampede"},
			{"id":1016,"episode_number":5,"title":"Red"}]}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response, exists := responses[r.URL.Path]
		if !exists {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, response)
	}))
	defer srv.Close()
	p := &provider{client: srv.Client(), baseURL: srv.URL}

	for _, tc := range []struct{ query, want string }{
		{"One Piece Kaï", kaiID},
		{"One Piece Kai (1999)", kaiID},
		{"One Piece Yabai", yabaiID},
		{"One Piece", ""},
		{"One Piece (2023)", ""},
	} {
		got, err := p.Search(t.Context(), &pluginv1.SearchMetadataRequest{Query: tc.query, ItemType: "series"})
		if err != nil {
			t.Fatal(err)
		}
		if tc.want == "" {
			if len(got.Results) != 0 {
				t.Errorf("search %q matched an ambiguous series", tc.query)
			}
			continue
		}
		if len(got.Results) != 1 || got.Results[0].ProviderId != tc.want {
			t.Errorf("search %q = %v, want %s", tc.query, got, tc.want)
		}
	}

	details, err := p.GetMetadata(t.Context(), &pluginv1.GetMetadataRequest{ProviderId: yabaiID, ItemType: "series"})
	if err != nil {
		t.Fatal(err)
	}
	people := details.GetItem().GetPeople()
	if len(people) != 3 || people[0].Name != "Mixouille" || people[0].PhotoPath != teamAvatar ||
		people[1].Name != "Johker" || people[1].PhotoPath != teamAvatar ||
		people[2].TmdbId != "560354" || people[2].PhotoPath != "https://image.tmdb.org/example.jpg" {
		t.Fatalf("unexpected FanKai credits: %v", people)
	}

	check := func(id string, sn int32, wantIDs, wantTitles []string) {
		t.Helper()
		got, err := p.GetEpisodes(t.Context(), &pluginv1.GetEpisodesRequest{SeriesProviderId: id, SeasonNumber: sn})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Episodes) != len(wantIDs) {
			t.Fatalf("series %s season %d returned %d episodes, want %d", id, sn, len(got.Episodes), len(wantIDs))
		}
		for i, ep := range got.Episodes {
			if ep.ProviderId != wantIDs[i] || ep.Title != wantTitles[i] || ep.SeasonNumber != sn {
				t.Errorf("series %s season %d entry %d = %v", id, sn, i, ep)
			}
			if sn == 0 && ep.EpisodeNumber != int32(i+1) {
				t.Errorf("film %s has episode number %d", ep.Title, ep.EpisodeNumber)
			}
			if ep.ProviderId == "1255" && (ep.EpisodeNumber != 68 || ep.StillPath == "") {
				t.Errorf("Yabai episode 68 lost FanKai numbering or its still: %v", ep)
			}
		}
	}
	check(kaiID, 8, []string{"723"}, []string{"Derrière le sourire"})
	check(yabaiID, 8, []string{"1254", "1255"}, []string{"L'île bipolaire", "Derrière le sourire"})
	check(kaiID, 0, nil, nil)
	check(yabaiID, 0, []string{"1013", "1014", "1012", "1015", "1016"}, []string{"Strong World", "Z", "Gold", "Stampede", "Red"})
}

func TestCatalogMatchesFanKaiEditions(t *testing.T) {
	var catalogRequests atomic.Int32
	responses := map[string]string{
		"/series": `[
			{"id":27,"title":"Bleach Yabai","year":2004,"original_title":"Bleach"},
			{"id":71,"title":"Hunter x Hunter Kaï (2011)","year":2011},
			{"id":82,"title":"Hunter x Hunter Kaï (1999)","year":1999},
			{"id":76,"title":"Frieren Henshū","year":2023},
			{"id":100,"title":"Dr.Stone Henshū","title_for_plex":"Dr Stone Henshū","year":2019},
			{"id":101,"title":"Dragon Ball GT Fan-Cut","year":1996},
			{"id":117,"title":"Re Zero Henshū","year":2020},
			{"id":49,"title":"Re Zero Kaï","year":2020}
		]`,
		"/series/76":            `{"id":76,"title":"Frieren Henshū","year":2023,"images":{"poster":"https://metadata.fankai.fr/series/76/image/poster","fanart":"https://metadata.fankai.fr/series/76/image/fanart"}}`,
		"/series/100":           `{"id":100,"title":"Dr.Stone Henshū","year":2019,"images":{"fanart":"https://metadata.fankai.fr/series/100/image/fanart","thumb":"https://metadata.fankai.fr/series/100/image/thumb"}}`,
		"/series/76/actors":     `{"actors":[]}`,
		"/series/76/seasons":    `{"seasons":[{"id":201,"season_number":0,"title":"Bonus"},{"id":202,"season_number":1,"title":"Voyage"}]}`,
		"/seasons/202/episodes": `{"episodes":[{"id":301,"episode_number":4,"title":"Un épisode FanKai"}]}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/series" {
			catalogRequests.Add(1)
		}
		if response, exists := responses[r.URL.Path]; exists {
			fmt.Fprint(w, response)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	p := &provider{client: srv.Client(), baseURL: srv.URL}
	for _, tc := range []struct {
		query   string
		year    int32
		knownID string
		want    string
	}{
		{query: "Dr Stone Henshu", want: "100"},
		{query: "Dragon Ball GT Fan Cut", want: "101"},
		{query: "Hunter x Hunter Kai", year: 1999, want: "82"},
		{query: "Hunter x Hunter Kaï (2011)", want: "71"},
		{query: "Hunter x Hunter Kaï", knownID: "82", want: "82"},
		{query: "Hunter x Hunter Kaï"},
		{query: "Hunter x Hunter Kaï (2011)", knownID: "82"},
		{query: "Frieren Henshu (2025)"},
		{query: "Bleach Yabai", want: "27"},
		{query: "Bleach Kaï"},
		{query: "Bleach"},
		{query: "Re:Zero Kaï", want: "49"},
		{query: "Re Zero Henshu", want: "117"},
		{knownID: "76", want: "76"},
		{knownID: "999"},
	} {
		got, err := p.Search(t.Context(), &pluginv1.SearchMetadataRequest{
			Query: tc.query, Year: tc.year, ProviderIds: providerIDs(tc.knownID), ItemType: "series",
		})
		if err != nil {
			t.Fatal(err)
		}
		if tc.want == "" {
			if len(got.Results) != 0 {
				t.Errorf("search %q matched %v", tc.query, got.Results)
			}
			continue
		}
		if len(got.Results) != 1 || got.Results[0].ProviderId != tc.want {
			t.Errorf("search %q = %v, want %s", tc.query, got.Results, tc.want)
		}
	}
	if got := catalogRequests.Load(); got != 1 {
		t.Fatalf("catalog was requested %d times, want 1", got)
	}

	details, err := p.GetMetadata(t.Context(), &pluginv1.GetMetadataRequest{ProviderId: "76", ItemType: "series"})
	if err != nil || details.GetItem().GetTitle() != "Frieren Henshū" {
		t.Fatalf("Frieren details = %v, %v", details, err)
	}
	seasons, err := p.GetSeasons(t.Context(), &pluginv1.GetSeasonsRequest{ProviderIds: providerIDs("76")})
	if err != nil || len(seasons.GetSeasons()) != 2 || seasons.Seasons[0].SeasonNumber != 0 {
		t.Fatalf("Frieren seasons = %v, %v", seasons, err)
	}
	episodes, err := p.GetEpisodes(t.Context(), &pluginv1.GetEpisodesRequest{SeriesProviderId: "76", SeasonNumber: 1})
	if err != nil || len(episodes.GetEpisodes()) != 1 || episodes.Episodes[0].EpisodeNumber != 4 {
		t.Fatalf("Frieren episodes = %v, %v", episodes, err)
	}
	images, err := p.GetImages(t.Context(), &pluginv1.GetImagesRequest{ProviderId: "76", ItemType: "series"})
	if err != nil || len(images.GetImages()) != 3 || images.Images[0].Kind != "poster" ||
		images.Images[2].Kind != "thumb" || images.Images[2].Url != images.Images[1].Url {
		t.Fatalf("Frieren artwork = %v, %v", images, err)
	}
	images, err = p.GetImages(t.Context(), &pluginv1.GetImagesRequest{ProviderId: "100", ItemType: "series"})
	if err != nil || len(images.GetImages()) != 2 || images.Images[1].Kind != "thumb" ||
		images.Images[1].Url != "https://metadata.fankai.fr/series/100/image/thumb" {
		t.Fatalf("Dr. Stone artwork = %v, %v", images, err)
	}
}
