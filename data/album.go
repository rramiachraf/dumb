package data

import (
	"encoding/json"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/rramiachraf/dumb/utils"
)

type AlbumPreview struct {
	Name        string
	Image       string
	ReleaseDate string
	URL         string
}

type Album struct {
	AlbumPreview
	Artist ArtistPreview
	About  string

	Tracks []Track
}

type Track struct {
	Title  string
	Url    string
	Number int
}

type albumMetadata struct {
	Album struct {
		Id                    int    `json:"id"`
		Image                 string `json:"cover_art_thumbnail_url"`
		Name                  string `json:"name"`
		ReleaseDate           string `json:"release_date_for_display"`
		Description           string `json:"description_preview"`
		artistPreviewMetadata `json:"artist"`
	}
	AlbumAppearances []AlbumAppearances `json:"album_appearances"`
}

type AlbumAppearances struct {
	Id          int `json:"id"`
	TrackNumber int `json:"track_number"`
	Song        struct {
		Title string `json:"title"`
		Url   string `json:"url"`
	}
}

type artistPreviewMetadata struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type albumPreloadedState struct {
	Islands struct {
		Album struct {
			Image                 string `json:"coverArtThumbnailUrl"`
			Name                  string `json:"name"`
			ReleaseDate           string `json:"releaseDateForDisplay"`
			Description           string `json:"descriptionPreview"`
			artistPreviewMetadata `json:"artist"`
		} `json:"album"`
		AlbumAppearances []struct {
			TrackNumber int `json:"trackNumber"`
			Song        struct {
				Title string `json:"title"`
				Url   string `json:"url"`
			} `json:"song"`
		} `json:"albumAppearances"`
	} `json:"islands"`
}

func (a *Album) parseAlbumData(doc *goquery.Document) error {
	pageMetadata, exists := doc.Find("meta[itemprop='page_data']").Attr("content")
	if exists && pageMetadata != "" {
		var albumMetadataFromPage albumMetadata
		if err := json.Unmarshal([]byte(pageMetadata), &albumMetadataFromPage); err != nil {
			return err
		}

		if albumMetadataFromPage.Album.Name != "" {
			albumData := albumMetadataFromPage.Album
			a.Artist = ArtistPreview{
				Name: albumData.artistPreviewMetadata.Name,
				URL:  utils.TrimURL(albumData.artistPreviewMetadata.URL),
			}
			a.Name = albumData.Name
			a.Image = albumData.Image
			a.About = albumData.Description
			a.ReleaseDate = albumData.ReleaseDate

			for _, track := range albumMetadataFromPage.AlbumAppearances {
				url := strings.ReplaceAll(track.Song.Url, "https://genius.com", "")
				a.Tracks = append(a.Tracks, Track{Title: track.Song.Title, Url: url, Number: track.TrackNumber})
			}

			return nil
		}
	}

	return a.parsePreloadedState(doc)
}

func (a *Album) parsePreloadedState(doc *goquery.Document) error {
	var state albumPreloadedState
	found, err := parsePreloadedState(doc, &state)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}

	albumData := state.Islands.Album
	a.Artist = ArtistPreview{
		Name: albumData.artistPreviewMetadata.Name,
		URL:  utils.TrimURL(albumData.artistPreviewMetadata.URL),
	}
	a.Name = albumData.Name
	a.Image = albumData.Image
	a.About = albumData.Description
	a.ReleaseDate = albumData.ReleaseDate

	for _, track := range state.Islands.AlbumAppearances {
		url := strings.ReplaceAll(track.Song.Url, "https://genius.com", "")
		a.Tracks = append(a.Tracks, Track{Title: track.Song.Title, Url: url, Number: track.TrackNumber})
	}

	return nil
}

func (a *Album) Parse(doc *goquery.Document) error {
	return a.parseAlbumData(doc)
}
