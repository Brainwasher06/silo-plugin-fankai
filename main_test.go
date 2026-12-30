package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
)

func TestOnePieceEditionsAndFanKaiNumbering(t *testing.T) {
	responses := map[string]string{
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
