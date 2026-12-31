package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"meapi/server/database"
	"meapi/server/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const watchLaterKey = "watch_later"

var ytHTTPClient = &http.Client{Timeout: 10 * time.Second}

func extractPlaylistID(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err == nil {
		if id := u.Query().Get("list"); id != "" {
			return id
		}
	}
	return ""
}

func extractVideoID(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	if host == "youtu.be" {
		return strings.TrimPrefix(u.Path, "/")
	}
	if strings.Contains(host, "youtube.com") {
		if v := u.Query().Get("v"); v != "" {
			return v
		}
		if strings.HasPrefix(u.Path, "/shorts/") {
			return strings.TrimPrefix(u.Path, "/shorts/")
		}
	}
	return ""
}

func fetchVideoTitleOEmbed(videoID string) string {
	target := fmt.Sprintf("https://www.youtube.com/oembed?url=https://www.youtube.com/watch?v=%s&format=json", url.QueryEscape(videoID))
	resp, err := ytHTTPClient.Get(target)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return "YouTube Video (" + videoID + ")"
	}
	defer resp.Body.Close()

	var body struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body.Title == "" {
		return "YouTube Video (" + videoID + ")"
	}
	return body.Title
}

func getOrCreateWatchLater() (models.Playlist, error) {
	var wl models.Playlist
	err := database.DB.Where("you_tube_playlist_id = ?", watchLaterKey).First(&wl).Error
	if err == nil {
		return wl, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return wl, err
	}
	wl = models.Playlist{
		YouTubePlaylistID: watchLaterKey,
		Title:             "Watch Later",
		IsWatchLater:      true,
	}
	err = database.DB.Create(&wl).Error
	return wl, err
}

func fetchPlaylistFromYouTubeAPI(playlistID, apiKey string) (string, []models.PlaylistVideo, error) {
	metaURL := fmt.Sprintf("https://www.googleapis.com/youtube/v3/playlists?part=snippet&id=%s&key=%s", url.QueryEscape(playlistID), url.QueryEscape(apiKey))
	metaResp, err := ytHTTPClient.Get(metaURL)
	if err != nil {
		return "", nil, err
	}
	defer metaResp.Body.Close()
	if metaResp.StatusCode != http.StatusOK {
		return "", nil, fmt.Errorf("YouTube playlists API returned %d", metaResp.StatusCode)
	}

	var meta struct {
		Items []struct {
			Snippet struct {
				Title string `json:"title"`
			} `json:"snippet"`
		} `json:"items"`
	}
	if err := json.NewDecoder(metaResp.Body).Decode(&meta); err != nil {
		return "", nil, err
	}
	if len(meta.Items) == 0 {
		return "", nil, errors.New("playlist not found or private")
	}
	title := meta.Items[0].Snippet.Title

	var videos []models.PlaylistVideo
	pageToken := ""
	for {
		itemsURL := fmt.Sprintf(
			"https://www.googleapis.com/youtube/v3/playlistItems?part=snippet&maxResults=50&playlistId=%s&key=%s",
			url.QueryEscape(playlistID),
			url.QueryEscape(apiKey),
		)
		if pageToken != "" {
			itemsURL += "&pageToken=" + url.QueryEscape(pageToken)
		}

		resp, err := ytHTTPClient.Get(itemsURL)
		if err != nil {
			return "", nil, err
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return "", nil, fmt.Errorf("YouTube playlistItems API returned %d", resp.StatusCode)
		}

		var data struct {
			NextPageToken string `json:"nextPageToken"`
			Items         []struct {
				Snippet struct {
					Title      string `json:"title"`
					Position   int    `json:"position"`
					ResourceID struct {
						VideoID string `json:"videoId"`
					} `json:"resourceId"`
				} `json:"snippet"`
			} `json:"items"`
		}
		err = json.NewDecoder(resp.Body).Decode(&data)
		resp.Body.Close()
		if err != nil {
			return "", nil, err
		}

		for _, item := range data.Items {
			vid := item.Snippet.ResourceID.VideoID
			if vid == "" || item.Snippet.Title == "Deleted video" || item.Snippet.Title == "Private video" {
				continue
			}
			videos = append(videos, models.PlaylistVideo{
				VideoID:  vid,
				Title:    item.Snippet.Title,
				Position: item.Snippet.Position,
			})
		}

		if data.NextPageToken == "" {
			break
		}
		pageToken = data.NextPageToken
	}

	return title, videos, nil
}

func GetPlaylists(c *gin.Context) {
	if _, err := getOrCreateWatchLater(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to initialize Watch Later"})
		return
	}

	playlists := make([]models.Playlist, 0)
	err := database.DB.
		Preload("Videos", func(db *gorm.DB) *gorm.DB {
			return db.Order("position asc, created_at desc")
		}).
		Order("is_watch_later desc, created_at desc").
		Find(&playlists).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch playlists"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"playlists": playlists})
}

func AddWatchLater(c *gin.Context) {
	var input struct {
		URL   string `json:"url" binding:"required"`
		Title string `json:"title"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url is required"})
		return
	}

	videoID := extractVideoID(input.URL)
	if videoID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid YouTube video URL"})
		return
	}

	wl, err := getOrCreateWatchLater()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load Watch Later"})
		return
	}

	title := strings.TrimSpace(input.Title)
	if title == "" {
		title = fetchVideoTitleOEmbed(videoID)
	}

	video := models.PlaylistVideo{
		PlaylistID: wl.ID,
		VideoID:    videoID,
		Title:      title,
		Position:   0,
	}

	err = database.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "playlist_id"}, {Name: "video_id"}},
		DoNothing: true,
	}).Create(&video).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save video"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"video": video})
}

func ImportPlaylist(c *gin.Context) {
	apiKey := os.Getenv("YOUTUBE_API_KEY")
	if apiKey == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "YOUTUBE_API_KEY is not configured on server"})
		return
	}

	var input struct {
		URL string `json:"url" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url is required"})
		return
	}

	playlistID := extractPlaylistID(input.URL)
	if playlistID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no list= playlist ID found in URL"})
		return
	}

	title, videos, err := fetchPlaylistFromYouTubeAPI(playlistID, apiKey)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	var pl models.Playlist
	err = database.DB.Where("you_tube_playlist_id = ?", playlistID).First(&pl).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		pl = models.Playlist{
			YouTubePlaylistID: playlistID,
			Title:             title,
			URL:               fmt.Sprintf("https://www.youtube.com/playlist?list=%s", playlistID),
		}
		if err := database.DB.Create(&pl).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create playlist"})
			return
		}
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	} else {
		database.DB.Model(&pl).Update("title", title)
	}

	for i := range videos {
		videos[i].PlaylistID = pl.ID
		database.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "playlist_id"}, {Name: "video_id"}},
			DoNothing: true,
		}).Create(&videos[i])
	}

	c.JSON(http.StatusOK, gin.H{"playlist_id": pl.ID, "title": title, "found_videos": len(videos)})
}

func TogglePlaylistVideo(c *gin.Context) {
	id := c.Param("id")
	var video models.PlaylistVideo
	if err := database.DB.First(&video, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	var input struct {
		Completed *bool `json:"completed" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "completed boolean is required"})
		return
	}

	updates := map[string]interface{}{"completed": *input.Completed}
	if *input.Completed {
		now := time.Now()
		updates["watched_at"] = &now
	} else {
		updates["watched_at"] = nil
	}

	if err := database.DB.Model(&video).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update video"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"video": video})
}

func DeletePlaylistVideo(c *gin.Context) {
	res := database.DB.Delete(&models.PlaylistVideo{}, c.Param("id"))
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete video"})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Video deleted"})
}

func DeletePlaylist(c *gin.Context) {
	var pl models.Playlist
	if err := database.DB.First(&pl, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Playlist not found"})
		return
	}
	if pl.IsWatchLater {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot delete built-in Watch Later"})
		return
	}
	if err := database.DB.Delete(&pl).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete playlist"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Playlist deleted"})
}
