//go:generate go tool oapi-codegen -config config.yaml https://fra1.mirror.jellyfin.org/releases/openapi/stable/jellyfin-openapi-12.4.json
package jellyfin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/viper"

	"github.com/donkahlero/galdr/config"
	"github.com/donkahlero/galdr/model"
)

var _ Jellyfin = (*jellyfin)(nil)

type Jellyfin interface {
	Login() error
	AlbumArtists() ([]*model.Artist, error)
	Albums(artist *model.Artist) ([]*model.Album, error)
	Tracks(album *model.Album) ([]*model.Track, error)
	Artwork(track *model.Track, width, height int32) ([]byte, error)
	Stream(track *model.Track) (io.ReadCloser, string, error)
	Download(track *model.Track) error
	ReportStart(track *model.Track) error
	ReportProgress(track *model.Track, position time.Duration, paused bool) error
	ReportStop(track *model.Track, position time.Duration) error
}

type jellyfin struct {
	client *ClientWithResponses
}

func New() (Jellyfin, error) {
	c, err := NewClientWithResponses(viper.GetString(config.KeyJellyfinURL), WithHTTPClient(&http.Client{}))
	if err != nil {
		return nil, err
	}

	return &jellyfin{
		client: c,
	}, nil
}

func (j *jellyfin) Login() error {
	resp, err := j.client.AuthenticateUserByNameWithResponse(context.Background(), AuthenticateUserByNameJSONRequestBody{
		Username: new(viper.GetString(config.KeyJellyfinUser)),
		Pw:       new(viper.GetString(config.KeyJellyfinPass)),
	}, authHeader(""))
	if err != nil {
		return err
	}

	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("login failed: status %d", resp.StatusCode())
	}

	var result AuthenticationResult
	if err := json.Unmarshal(resp.Body, &result); err != nil {
		return fmt.Errorf("decode login response: %w", err)
	}

	if result.AccessToken == nil {
		return errors.New("login response contains no access token")
	}

	if baseClient, ok := j.client.ClientInterface.(*Client); ok {
		baseClient.RequestEditors = append(baseClient.RequestEditors, authHeader(*result.AccessToken))
	}

	return nil
}

// AlbumArtists returns all album artists. Their Albums are not loaded.
func (j *jellyfin) AlbumArtists() ([]*model.Artist, error) {
	resp, err := j.client.GetAlbumArtistsWithResponse(context.Background(), &GetAlbumArtistsParams{})
	if err != nil {
		return nil, err
	}

	items, err := decodeItems(resp.StatusCode(), resp.Body)
	if err != nil {
		return nil, fmt.Errorf("fetch album artists: %w", err)
	}

	ret := make([]*model.Artist, 0, len(items))

	for _, item := range items {
		if item.Name == nil || item.Id == nil {
			continue
		}

		ret = append(ret, &model.Artist{
			ID:   *item.Id,
			Name: *item.Name,
		})
	}

	return ret, nil
}

// Albums returns all albums of the artist and sets them as artist.Albums.
func (j *jellyfin) Albums(artist *model.Artist) ([]*model.Album, error) {
	resp, err := j.client.GetItemsWithResponse(context.Background(), &GetItemsParams{
		AlbumArtistIds:   new([]uuid.UUID{artist.ID}),
		IncludeItemTypes: new([]BaseItemKind{BaseItemKindMusicAlbum}),
		Recursive:        new(true),
		SortBy:           new([]ItemSortBy{ItemSortByProductionYear, ItemSortBySortName}),
	})
	if err != nil {
		return nil, err
	}

	items, err := decodeItems(resp.StatusCode(), resp.Body)
	if err != nil {
		return nil, fmt.Errorf("fetch albums of %s: %w", artist, err)
	}

	ret := make([]*model.Album, 0, len(items))

	for _, item := range items {
		if item.Name == nil || item.Id == nil {
			continue
		}

		ret = append(ret, &model.Album{
			ID:     *item.Id,
			Artist: artist,
			Name:   *item.Name,
		})
	}

	return ret, nil
}

func (j *jellyfin) Tracks(album *model.Album) ([]*model.Track, error) {
	resp, err := j.client.GetItemsWithResponse(context.Background(), &GetItemsParams{
		ParentId:         &album.ID,
		IncludeItemTypes: new([]BaseItemKind{BaseItemKindAudio}),
		Recursive:        new(true),
		SortBy: new([]ItemSortBy{
			ItemSortByParentIndexNumber,
			ItemSortByIndexNumber,
			ItemSortBySortName,
		}),
	})
	if err != nil {
		return nil, err
	}

	items, err := decodeItems(resp.StatusCode(), resp.Body)
	if err != nil {
		return nil, fmt.Errorf("fetch tracks of %s: %w", album, err)
	}

	ret := make([]*model.Track, 0, len(items))

	for _, item := range items {
		if item.Name == nil || item.Id == nil {
			continue
		}

		track := &model.Track{
			ID:    *item.Id,
			Album: album,
			Name:  *item.Name,
		}

		if item.IndexNumber != nil {
			track.Number = int(*item.IndexNumber)
		}

		if item.ParentIndexNumber != nil {
			track.Disc = int(*item.ParentIndexNumber)
		}

		ret = append(ret, track)
	}

	return ret, nil
}

func (j *jellyfin) Artwork(track *model.Track, width, height int32) ([]byte, error) {
	resp, err := j.client.GetItemImageWithResponse(context.Background(), track.Album.ID, Primary, &GetItemImageParams{
		Width:  &width,
		Height: &height,
		Format: new(Png),
	})
	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("artwork %s: unexpected status %d", track, resp.StatusCode())
	}

	return resp.Body, nil
}

// Stream opens an audio stream of the track and returns the body together with
// its media type, e.g. "audio/flac". The server only transcodes if the original
// container isn't supported. The caller must close the body.
func (j *jellyfin) Stream(track *model.Track) (io.ReadCloser, string, error) {
	resp, err := j.client.GetUniversalAudioStream(
		context.Background(),
		track.ID,
		&GetUniversalAudioStreamParams{
			Container: new([]string{
				"flac",
				"mp3",
				"wav",
			}),
			TranscodingContainer: new("flac"),
			TranscodingProtocol:  new(MediaStreamProtocolHttp),
		},
	)
	if err != nil {
		return nil, "", err
	}

	if resp.StatusCode != http.StatusOK {
		if err := resp.Body.Close(); err != nil {
			return nil, "", fmt.Errorf("stream %s: close body: %w", track, err)
		}

		return nil, "", fmt.Errorf("stream %s: unexpected status %d", track, resp.StatusCode)
	}

	mediaType, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil {
		if err := resp.Body.Close(); err != nil {
			return nil, "", fmt.Errorf("stream %s: close body: %w", track, err)
		}

		return nil, "", fmt.Errorf("stream %s: parse content type: %w", track, err)
	}

	return resp.Body, mediaType, nil
}

// Download fetches the original file of the track and sets track.Data and track.FileName.
func (j *jellyfin) Download(track *model.Track) error {
	resp, err := j.client.GetDownloadWithResponse(context.Background(), track.ID)
	if err != nil {
		return err
	}

	if resp.StatusCode() != http.StatusOK {
		return fmt.Errorf("download %s: unexpected status %d", track, resp.StatusCode())
	}

	track.Data = resp.Body
	track.FileName = fileName(resp.HTTPResponse.Header, track.Name)

	return nil
}

// fileName takes the file name from the Content-Disposition header and falls back
// to the given name plus an extension derived from the Content-Type.
func fileName(header http.Header, fallback string) string {
	if _, params, err := mime.ParseMediaType(header.Get("Content-Disposition")); err == nil {
		if name := filepath.Base(params["filename"]); name != "." && name != "/" {
			return name
		}
	}

	if mediaType, _, err := mime.ParseMediaType(header.Get("Content-Type")); err == nil {
		if exts, err := mime.ExtensionsByType(mediaType); err == nil && len(exts) > 0 {
			return fallback + exts[0]
		}
	}

	return fallback
}

func (j *jellyfin) ReportStart(track *model.Track) error {
	resp, err := j.client.ReportPlaybackStartWithResponse(context.Background(), ReportPlaybackStartJSONRequestBody{
		ItemId:     &track.ID,
		PlayMethod: new(DirectPlay),
		CanSeek:    new(false),
	})
	if err != nil {
		return fmt.Errorf("report start of %s: %w", track, err)
	}

	if resp.StatusCode() != http.StatusNoContent {
		return fmt.Errorf("report start of %s: unexpected status %d", track, resp.StatusCode())
	}

	return nil
}

func (j *jellyfin) ReportProgress(track *model.Track, position time.Duration, paused bool) error {
	resp, err := j.client.ReportPlaybackProgressWithResponse(context.Background(), ReportPlaybackProgressJSONRequestBody{
		ItemId:        &track.ID,
		PlayMethod:    new(DirectPlay),
		CanSeek:       new(false),
		IsPaused:      &paused,
		PositionTicks: new(int64(position / 100)),
	})
	if err != nil {
		return fmt.Errorf("report progress of %s: %w", track, err)
	}

	if resp.StatusCode() != http.StatusNoContent {
		return fmt.Errorf("report progress of %s: unexpected status %d", track, resp.StatusCode())
	}

	return nil
}

func (j *jellyfin) ReportStop(track *model.Track, position time.Duration) error {
	resp, err := j.client.ReportPlaybackStoppedWithResponse(context.Background(), ReportPlaybackStoppedJSONRequestBody{
		ItemId:        &track.ID,
		PositionTicks: new(int64(position / 100)),
	})
	if err != nil {
		return fmt.Errorf("report stop of %s: %w", track, err)
	}

	if resp.StatusCode() != http.StatusNoContent {
		return fmt.Errorf("report stop of %s: unexpected status %d", track, resp.StatusCode())
	}

	return nil
}

// decodeItems decodes the body manually, because the generated client only fills
// JSON200 for an exact "application/json" Content-Type.
func decodeItems(statusCode int, body []byte) ([]BaseItemDto, error) {
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", statusCode)
	}

	var result BaseItemDtoQueryResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if result.Items == nil {
		return nil, nil
	}

	return *result.Items, nil
}

func authHeader(accessToken string) func(context.Context, *http.Request) error {
	authorization := "MediaBrowser Client=\"galdr\""
	authorization += ", Device=\"PC\""
	authorization += ", DeviceId=\"galdr-alpha-01\""
	authorization += ", Version=\"1.0.0\""

	if accessToken != "" {
		authorization += ", Token=\"" + accessToken + "\""
	}

	return func(ctx context.Context, req *http.Request) error {
		req.Header.Set("Authorization", authorization)
		req.Header.Set("Content-Type", "application/json")

		return nil
	}
}
