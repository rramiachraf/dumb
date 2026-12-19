package data

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func docFromHTML(t *testing.T, markup string) *goquery.Document {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(markup))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func preloadedStateDoc(t *testing.T, state any) *goquery.Document {
	t.Helper()
	b, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	escaped := strings.NewReplacer(
		`\`, `\\`,
		`'`, `\'`,
		`"`, `\"`,
	).Replace(string(b))
	markup := fmt.Sprintf(
		`<html><head><script>window.__PRELOADED_STATE__ = JSON.parse('%s');</script></head><body></body></html>`,
		escaped,
	)
	return docFromHTML(t, markup)
}

func metaPageDataDoc(t *testing.T, state any) *goquery.Document {
	t.Helper()
	b, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	markup := fmt.Sprintf(`<html><head><meta itemprop="page_data" content="%s"></head><body></body></html>`, html.EscapeString(string(b)))
	return docFromHTML(t, markup)
}

func TestArtistPreloadedState(t *testing.T) {
	doc := preloadedStateDoc(t, map[string]any{
		"profilePage": map[string]any{
			"artist":       1,
			"artistAlbums": []int{2, 1},
		},
		"entities": map[string]any{
			"artists": map[string]any{
				"1": map[string]any{
					"name":               "Test Artist",
					"descriptionPreview": "It's a \"great\" artist\nwith a newline",
					"imageUrl":           "https://images.genius.com/artist.jpg",
				},
			},
			"albums": map[string]any{
				"1": map[string]any{
					"name":                  "First Album",
					"coverArtThumbnailUrl":  "https://images.genius.com/first.jpg",
					"releaseDateForDisplay": "January 1, 2020",
					"url":                   "https://genius.com/albums/Test-artist/First-album",
				},
				"2": map[string]any{
					"name":                  "Second Album",
					"coverArtThumbnailUrl":  "https://images.genius.com/second.jpg",
					"releaseDateForDisplay": "February 2, 2021",
					"url":                   "https://genius.com/albums/Test-artist/Second-album",
				},
			},
		},
	})

	var artist Artist
	if err := artist.Parse(doc); err != nil {
		t.Fatal(err)
	}

	if artist.Name != "Test Artist" {
		t.Fatalf("expected artist name %q, got %q", "Test Artist", artist.Name)
	}
	if artist.Description != "It's a \"great\" artist\nwith a newline" {
		t.Fatalf("unexpected description: %q", artist.Description)
	}
	if artist.Image != "https://images.genius.com/artist.jpg" {
		t.Fatalf("unexpected image: %q", artist.Image)
	}
	if len(artist.Albums) != 2 {
		t.Fatalf("expected 2 albums, got %d", len(artist.Albums))
	}
	if artist.Albums[0].Name != "Second Album" || artist.Albums[0].ReleaseDate != "February 2, 2021" {
		t.Fatalf("unexpected first album: %+v", artist.Albums[0])
	}
	if artist.Albums[0].URL != "/albums/Test-artist/Second-album" {
		t.Fatalf("unexpected album URL: %q", artist.Albums[0].URL)
	}
	if artist.Albums[1].Name != "First Album" {
		t.Fatalf("unexpected second album: %+v", artist.Albums[1])
	}
}

func TestArtistLegacyPageData(t *testing.T) {
	doc := metaPageDataDoc(t, map[string]any{
		"artist": map[string]any{
			"name":                "Legacy Artist",
			"description_preview": "Legacy description",
			"image_url":           "https://images.genius.com/legacy-artist.jpg",
		},
		"artist_albums": []map[string]any{
			{
				"name":                     "Legacy Album",
				"cover_art_thumbnail_url":  "https://images.genius.com/legacy-album.jpg",
				"release_date_for_display": "March 3, 2010",
				"url":                      "https://genius.com/albums/Legacy-artist/Legacy-album",
			},
		},
	})

	var artist Artist
	if err := artist.Parse(doc); err != nil {
		t.Fatal(err)
	}

	if artist.Name != "Legacy Artist" || artist.Description != "Legacy description" {
		t.Fatalf("unexpected artist: %+v", artist)
	}
	if len(artist.Albums) != 1 || artist.Albums[0].Name != "Legacy Album" {
		t.Fatalf("unexpected albums: %+v", artist.Albums)
	}
}

func TestAlbumPreloadedState(t *testing.T) {
	doc := preloadedStateDoc(t, map[string]any{
		"islands": map[string]any{
			"album": map[string]any{
				"name":                  "Test Album",
				"coverArtThumbnailUrl":  "https://images.genius.com/album.jpg",
				"releaseDateForDisplay": "May 17, 2013",
				"descriptionPreview":    "Album description",
				"artist": map[string]any{
					"name": "Test Artist",
					"url":  "https://genius.com/artists/Test-artist",
				},
			},
			"albumAppearances": []map[string]any{
				{
					"trackNumber": 1,
					"song": map[string]any{
						"title": "First Track",
						"url":   "https://genius.com/Test-artist-first-track-lyrics",
					},
				},
			},
		},
	})

	var album Album
	if err := album.Parse(doc); err != nil {
		t.Fatal(err)
	}

	if album.Name != "Test Album" || album.ReleaseDate != "May 17, 2013" || album.About != "Album description" {
		t.Fatalf("unexpected album: %+v", album)
	}
	if album.Artist.Name != "Test Artist" || album.Artist.URL != "/artists/Test-artist" {
		t.Fatalf("unexpected artist: %+v", album.Artist)
	}
	if len(album.Tracks) != 1 || album.Tracks[0].Title != "First Track" || album.Tracks[0].Url != "/Test-artist-first-track-lyrics" {
		t.Fatalf("unexpected tracks: %+v", album.Tracks)
	}
}

func TestAlbumNormalizedPreloadedState(t *testing.T) {
	doc := preloadedStateDoc(t, map[string]any{
		"albumPage": map[string]any{
			"album": 1249102,
		},
		"entities": map[string]any{
			"albums": map[string]any{
				"1249102": map[string]any{
					"name":                  "Test Album",
					"coverArtThumbnailUrl":  "https://images.genius.com/album.jpg",
					"releaseDateForDisplay": "Sep. 18, 2024",
					"descriptionPreview":    "Album description",
					"artist":                946,
					"tracklist":             []int{10923961, 10234227},
				},
			},
			"artists": map[string]any{
				"946": map[string]any{
					"name": "Killah Priest",
					"url":  "https://genius.com/artists/Killah-priest",
				},
			},
			"songs": map[string]any{
				"10923961": map[string]any{
					"title": "Pleroma",
					"url":   "https://genius.com/Killah-priest-pleroma-lyrics",
				},
				"10234227": map[string]any{
					"title": "Anak (Winged People 2)",
					"url":   "https://genius.com/Killah-priest-anak-winged-people-2-lyrics",
				},
			},
			"albumAppearances": map[string]any{
				"10923961": map[string]any{
					"trackNumber": 1,
					"song":        10923961,
				},
				"10234227": map[string]any{
					"trackNumber": 5,
					"song":        10234227,
				},
			},
		},
	})

	var album Album
	if err := album.Parse(doc); err != nil {
		t.Fatal(err)
	}

	if album.Name != "Test Album" || album.ReleaseDate != "Sep. 18, 2024" || album.About != "Album description" {
		t.Fatalf("unexpected album: %+v", album)
	}
	if album.Artist.Name != "Killah Priest" || album.Artist.URL != "/artists/Killah-priest" {
		t.Fatalf("unexpected artist: %+v", album.Artist)
	}
	if len(album.Tracks) != 2 {
		t.Fatalf("expected 2 tracks, got %d", len(album.Tracks))
	}
	if album.Tracks[0].Title != "Pleroma" || album.Tracks[0].Url != "/Killah-priest-pleroma-lyrics" || album.Tracks[0].Number != 1 {
		t.Fatalf("unexpected first track: %+v", album.Tracks[0])
	}
	if album.Tracks[1].Title != "Anak (Winged People 2)" || album.Tracks[1].Number != 5 {
		t.Fatalf("unexpected second track: %+v", album.Tracks[1])
	}
}

func TestUnquoteJSString(t *testing.T) {
	got, err := unquoteJSString(`{\"a\":\"It\'s \\n \u0041 \uD83D\uDE00\"}`)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"a":"It's \n A 😀"}`
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}
