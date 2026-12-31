package models

import "time"

type Playlist struct {
	ID                uint            `json:"id" gorm:"primaryKey"`
	YouTubePlaylistID string          `json:"youtube_playlist_id" gorm:"not null;uniqueIndex"`
	Title             string          `json:"title" gorm:"not null"`
	URL               string          `json:"url"`
	IsWatchLater      bool            `json:"is_watch_later" gorm:"default:false"`
	Videos            []PlaylistVideo `json:"videos" gorm:"foreignKey:PlaylistID;constraint:OnDelete:CASCADE"`
	CreatedAt         time.Time       `json:"created_at"`
}

type PlaylistVideo struct {
	ID         uint       `json:"id" gorm:"primaryKey"`
	PlaylistID uint       `json:"playlist_id" gorm:"not null;uniqueIndex:idx_playlist_video"`
	VideoID    string     `json:"video_id" gorm:"not null;uniqueIndex:idx_playlist_video"`
	Title      string     `json:"title" gorm:"not null"`
	Position   int        `json:"position"`
	Completed  bool       `json:"completed" gorm:"default:false"`
	WatchedAt  *time.Time `json:"watched_at"`
	CreatedAt  time.Time  `json:"created_at"`
}
