package main

import (
	"context"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const catalogTTL = 5 * time.Minute

func (p *provider) seriesCatalog(ctx context.Context) ([]show, error) {
	p.catalogMu.Lock()
	defer p.catalogMu.Unlock()
	if time.Now().Before(p.catalogExpires) {
		return p.catalog, nil
	}
	var items []show
	if err := p.request(ctx, "/series", &items); err != nil {
		return nil, err
	}
	p.catalog = items
	p.catalogExpires = time.Now().Add(catalogTTL)
	return items, nil
}

func (p *provider) matchSeries(ctx context.Context, query string, year int32, id string) (show, error) {
	name, titleYear := seriesTitleKey(query)
	if titleYear != 0 {
		year = titleYear
	}
	if name != "" {
		items, err := p.seriesCatalog(ctx)
		if err != nil {
			return show{}, err
		}
		var match show
		hasNamedMatch := false
		for _, item := range items {
			if item.ID <= 0 || !item.matchesTitle(name) {
				continue
			}
			hasNamedMatch = true
			if (year != 0 && item.Year != year) || (id != "" && strconv.Itoa(item.ID) != id) {
				continue
			}
			if match.ID != 0 && match.ID != item.ID {
				return show{}, nil
			}
			match = item
		}
		if hasNamedMatch || id == "" {
			return match, nil
		}
	}
	if id == "" {
		return show{}, nil
	}
	item, err := p.getShow(ctx, id)
	if status.Code(err) == codes.NotFound {
		return show{}, nil
	}
	return item, err
}

func (item show) matchesTitle(name string) bool {
	for _, title := range []string{item.Title, item.ShowTitle, item.PlexTitle} {
		if key, _ := seriesTitleKey(title); key == name {
			return true
		}
	}
	return false
}

func seriesTitleKey(title string) (string, int32) {
	// Retain the edition marker and normalize only spelling and punctuation.
	title = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) || r == '\'' || r == '’' {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(title))
	words := strings.FieldsFunc(title, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	var year int32
	if len(words) > 1 {
		last := words[len(words)-1]
		if value, err := strconv.Atoi(last); err == nil && len(last) == 4 && value >= 1900 && value <= 2099 {
			year = int32(value)
			words = words[:len(words)-1]
		}
	}
	return strings.Join(words, " "), year
}
