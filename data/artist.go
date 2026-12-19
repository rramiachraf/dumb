package data

import (
	"encoding/json"
	"strconv"

	"github.com/PuerkitoBio/goquery"
	"github.com/rramiachraf/dumb/utils"
)

type ArtistPreview struct {
	Name string
	URL  string
}

type Artist struct {
	Name        string
	Description string
	Albums      []AlbumPreview
	Image       string
}

type artistMetadata struct {
	Artist struct {
		Id          int    `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description_preview"`
		Image       string `json:"image_url"`
	}
	Albums []struct {
		Id          int    `json:"id"`
		Image       string `json:"cover_art_thumbnail_url"`
		Name        string `json:"name"`
		ReleaseDate string `json:"release_date_for_display"`
		URL         string `json:"url"`
	} `json:"artist_albums"`
}

type artistPreloadedState struct {
	ProfilePage struct {
		Artist       int   `json:"artist"`
		ArtistAlbums []int `json:"artistAlbums"`
	} `json:"profilePage"`
	Entities struct {
		Artists map[string]struct {
			Name        string `json:"name"`
			Description string `json:"descriptionPreview"`
			Image       string `json:"imageUrl"`
		} `json:"artists"`
		Albums map[string]struct {
			Name        string `json:"name"`
			Image       string `json:"coverArtThumbnailUrl"`
			ReleaseDate string `json:"releaseDateForDisplay"`
			URL         string `json:"url"`
		} `json:"albums"`
	} `json:"entities"`
}

func (a *Artist) parseArtistData(doc *goquery.Document) error {
	pageMetadata, exists := doc.Find("meta[itemprop='page_data']").Attr("content")
	if exists && pageMetadata != "" {
		var artistMetadataFromPage artistMetadata
		if err := json.Unmarshal([]byte(pageMetadata), &artistMetadataFromPage); err != nil {
			return err
		}

		if artistMetadataFromPage.Artist.Name != "" {
			a.Name = artistMetadataFromPage.Artist.Name
			a.Description = artistMetadataFromPage.Artist.Description
			a.Image = artistMetadataFromPage.Artist.Image

			for _, album := range artistMetadataFromPage.Albums {
				a.Albums = append(a.Albums, AlbumPreview{
					Name:        album.Name,
					Image:       album.Image,
					ReleaseDate: album.ReleaseDate,
					URL:         utils.TrimURL(album.URL),
				})
			}

			return nil
		}
	}

	return a.parsePreloadedState(doc)
}

func (a *Artist) parsePreloadedState(doc *goquery.Document) error {
	var state artistPreloadedState
	found, err := parsePreloadedState(doc, &state)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}

	artist, ok := state.Entities.Artists[strconv.Itoa(state.ProfilePage.Artist)]
	if !ok {
		return nil
	}

	a.Name = artist.Name
	a.Description = artist.Description
	a.Image = artist.Image

	for _, id := range state.ProfilePage.ArtistAlbums {
		album, ok := state.Entities.Albums[strconv.Itoa(id)]
		if !ok {
			continue
		}

		a.Albums = append(a.Albums, AlbumPreview{
			Name:        album.Name,
			Image:       album.Image,
			ReleaseDate: album.ReleaseDate,
			URL:         utils.TrimURL(album.URL),
		})
	}

	return nil
}

func (a *Artist) Parse(doc *goquery.Document) error {
	return a.parseArtistData(doc)
}
