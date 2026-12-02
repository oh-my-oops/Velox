package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/audiotrackerr"
	"github.com/oh-my-oops/velox/internal/apperror/autherr"
	"github.com/oh-my-oops/velox/internal/apperror/subtitleerr"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/service"
)

// SubtitleHandler handles subtitle HTTP requests
type SubtitleHandler struct {
	svc *service.SubtitleService
}

func NewSubtitleHandler(svc *service.SubtitleService) *SubtitleHandler {
	return &SubtitleHandler{svc: svc}
}

// ListByMediaFile returns all subtitles for a media file
func (h *SubtitleHandler) ListByMediaFile(w http.ResponseWriter, r *http.Request) {
	mediaFileID, err := parseID(r, "media_file_id")
	if err != nil {
		respondErr(w, r, apperror.Validation("media_file_id", "invalid media_file_id"))
		return
	}

	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	subtitles, err := h.svc.ListByMediaFile(r.Context(), mediaFileID, userID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list subtitles: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, subtitles)
}

// Get returns a subtitle by ID
func (h *SubtitleHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	subtitle, err := h.svc.Get(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		respondErr(w, r, subtitleerr.NotFound())
		return
	}
	if err != nil {
		respondErr(w, r, fmt.Errorf("get subtitle: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, subtitle)
}

// CreateRequest represents a subtitle creation request
type CreateSubtitleRequest struct {
	MediaFileID int64  `json:"media_file_id"`
	Language    string `json:"language"`
	Codec       string `json:"codec"`
	Title       string `json:"title"`
	IsEmbedded  bool   `json:"is_embedded"`
	StreamIndex int    `json:"stream_index"`
	FilePath    string `json:"file_path"`
	IsForced    bool   `json:"is_forced"`
	IsDefault   bool   `json:"is_default"`
	IsSDH       bool   `json:"is_sdh"`
}

// Create creates a new subtitle
func (h *SubtitleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateSubtitleRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	subtitle := &model.Subtitle{
		MediaFileID: req.MediaFileID,
		Language:    req.Language,
		Codec:       req.Codec,
		Title:       req.Title,
		IsEmbedded:  req.IsEmbedded,
		StreamIndex: req.StreamIndex,
		FilePath:    req.FilePath,
		IsForced:    req.IsForced,
		IsDefault:   req.IsDefault,
		IsSDH:       req.IsSDH,
	}

	if err := h.svc.Create(r.Context(), subtitle); err != nil {
		respondErr(w, r, fmt.Errorf("create subtitle: %w", err))
		return
	}
	respondJSON(w, http.StatusCreated, subtitle)
}

// UpdateRequest represents a subtitle update request
type UpdateSubtitleRequest struct {
	Language    string `json:"language"`
	Codec       string `json:"codec"`
	Title       string `json:"title"`
	IsEmbedded  bool   `json:"is_embedded"`
	StreamIndex int    `json:"stream_index"`
	FilePath    string `json:"file_path"`
	IsForced    bool   `json:"is_forced"`
	IsDefault   bool   `json:"is_default"`
	IsSDH       bool   `json:"is_sdh"`
}

// Update updates a subtitle
func (h *SubtitleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	subtitle, err := h.svc.Get(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		respondErr(w, r, subtitleerr.NotFound())
		return
	}
	if err != nil {
		respondErr(w, r, fmt.Errorf("get subtitle: %w", err))
		return
	}

	var req UpdateSubtitleRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	subtitle.Language = req.Language
	subtitle.Codec = req.Codec
	subtitle.Title = req.Title
	subtitle.IsEmbedded = req.IsEmbedded
	subtitle.StreamIndex = req.StreamIndex
	subtitle.FilePath = req.FilePath
	subtitle.IsForced = req.IsForced
	subtitle.IsDefault = req.IsDefault
	subtitle.IsSDH = req.IsSDH

	if err := h.svc.Update(r.Context(), subtitle); err != nil {
		respondErr(w, r, fmt.Errorf("update subtitle: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, subtitle)
}

// Delete deletes a subtitle
func (h *SubtitleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	userID, isAdmin, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	if err := h.svc.Delete(r.Context(), id, userID, isAdmin); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			respondErr(w, r, subtitleerr.NotFound())
			return
		}
		if errors.Is(err, service.ErrForbidden) {
			respondErr(w, r, subtitleerr.DeleteForbidden())
			return
		}
		respondErr(w, r, fmt.Errorf("delete subtitle: %w", err))
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}

// Serve serves subtitle content as WebVTT.
func (h *SubtitleHandler) Serve(w http.ResponseWriter, r *http.Request) {
	subtitleID, err := parseID(r, "subtitle_id")
	if err != nil {
		respondErr(w, r, apperror.Validation("subtitle_id", "invalid subtitle_id"))
		return
	}

	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
	// "private": subtitles can be a user's own upload, so a shared cache must
	// never hold one and hand it to a different user. Browser caching, which is
	// where the win actually is, still applies.
	w.Header().Set("Cache-Control", "private, max-age=3600")

	data, err := h.svc.ServeContent(r.Context(), subtitleID, userID)
	if errors.Is(err, service.ErrNotFound) {
		respondErr(w, r, subtitleerr.ContentNotFound())
		return
	}
	if err != nil {
		respondErr(w, r, fmt.Errorf("serve subtitle: %w", err))
		return
	}
	_, _ = w.Write(data)
}

// SetDefault sets a subtitle as default
func (h *SubtitleHandler) SetDefault(w http.ResponseWriter, r *http.Request) {
	mediaFileID, err := parseID(r, "media_file_id")
	if err != nil {
		respondErr(w, r, apperror.Validation("media_file_id", "invalid media_file_id"))
		return
	}

	subtitleID, err := parseID(r, "subtitle_id")
	if err != nil {
		respondErr(w, r, apperror.Validation("subtitle_id", "invalid subtitle_id"))
		return
	}

	if err := h.svc.SetDefault(r.Context(), mediaFileID, subtitleID); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			respondErr(w, r, subtitleerr.NotFound())
			return
		}
		respondErr(w, r, fmt.Errorf("set default subtitle: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "default set"})
}

// Translate translates a subtitle to a target language using DeepL (primary) or Google (fallback).
// POST /api/subtitles/{id}/translate
func (h *SubtitleHandler) Translate(w http.ResponseWriter, r *http.Request) {
	subtitleID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid subtitle id"))
		return
	}

	var req struct {
		TargetLanguage string `json:"target_language"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}
	if req.TargetLanguage == "" {
		respondErr(w, r, apperror.Validation("target_language", "target_language required"))
		return
	}

	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}

	sub, err := h.svc.Translate(r.Context(), subtitleID, userID, req.TargetLanguage)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			respondErr(w, r, subtitleerr.NotFound())
			return
		}
		respondErr(w, r, fmt.Errorf("translate subtitle: %w", err))
		return
	}

	respondJSON(w, http.StatusOK, sub)
}

// AudioTrackHandler handles audio track HTTP requests
type AudioTrackHandler struct {
	svc *service.AudioTrackService
}

func NewAudioTrackHandler(svc *service.AudioTrackService) *AudioTrackHandler {
	return &AudioTrackHandler{svc: svc}
}

// ListByMediaFile returns all audio tracks for a media file
func (h *AudioTrackHandler) ListByMediaFile(w http.ResponseWriter, r *http.Request) {
	mediaFileID, err := parseID(r, "media_file_id")
	if err != nil {
		respondErr(w, r, apperror.Validation("media_file_id", "invalid media_file_id"))
		return
	}

	tracks, err := h.svc.ListByMediaFile(r.Context(), mediaFileID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list audio tracks: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, tracks)
}

// Get returns an audio track by ID
func (h *AudioTrackHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	track, err := h.svc.Get(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		respondErr(w, r, audiotrackerr.NotFound())
		return
	}
	if err != nil {
		respondErr(w, r, fmt.Errorf("get audio track: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, track)
}

// CreateAudioTrackRequest represents an audio track creation request
type CreateAudioTrackRequest struct {
	MediaFileID   int64  `json:"media_file_id"`
	StreamIndex   int    `json:"stream_index"`
	Codec         string `json:"codec"`
	Language      string `json:"language"`
	Channels      int    `json:"channels"`
	ChannelLayout string `json:"channel_layout"`
	Bitrate       int    `json:"bitrate"`
	Title         string `json:"title"`
	IsDefault     bool   `json:"is_default"`
}

// Create creates a new audio track
func (h *AudioTrackHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateAudioTrackRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	track := &model.AudioTrack{
		MediaFileID:   req.MediaFileID,
		StreamIndex:   req.StreamIndex,
		Codec:         req.Codec,
		Language:      req.Language,
		Channels:      req.Channels,
		ChannelLayout: req.ChannelLayout,
		Bitrate:       req.Bitrate,
		Title:         req.Title,
		IsDefault:     req.IsDefault,
	}

	if err := h.svc.Create(r.Context(), track); err != nil {
		respondErr(w, r, fmt.Errorf("create audio track: %w", err))
		return
	}
	respondJSON(w, http.StatusCreated, track)
}

// UpdateAudioTrackRequest represents an audio track update request
type UpdateAudioTrackRequest struct {
	Codec         string `json:"codec"`
	Language      string `json:"language"`
	Channels      int    `json:"channels"`
	ChannelLayout string `json:"channel_layout"`
	Bitrate       int    `json:"bitrate"`
	Title         string `json:"title"`
	IsDefault     bool   `json:"is_default"`
}

// Update updates an audio track
func (h *AudioTrackHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	track, err := h.svc.Get(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		respondErr(w, r, audiotrackerr.NotFound())
		return
	}
	if err != nil {
		respondErr(w, r, fmt.Errorf("get audio track: %w", err))
		return
	}

	var req UpdateAudioTrackRequest
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}

	track.Codec = req.Codec
	track.Language = req.Language
	track.Channels = req.Channels
	track.ChannelLayout = req.ChannelLayout
	track.Bitrate = req.Bitrate
	track.Title = req.Title
	track.IsDefault = req.IsDefault

	if err := h.svc.Update(r.Context(), track); err != nil {
		respondErr(w, r, fmt.Errorf("update audio track: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, track)
}

// Delete deletes an audio track
func (h *AudioTrackHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			respondErr(w, r, audiotrackerr.NotFound())
			return
		}
		respondErr(w, r, fmt.Errorf("delete audio track: %w", err))
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}

// SetDefault sets an audio track as default
func (h *AudioTrackHandler) SetDefault(w http.ResponseWriter, r *http.Request) {
	mediaFileID, err := parseID(r, "media_file_id")
	if err != nil {
		respondErr(w, r, apperror.Validation("media_file_id", "invalid media_file_id"))
		return
	}

	trackID, err := parseID(r, "track_id")
	if err != nil {
		respondErr(w, r, apperror.Validation("track_id", "invalid track_id"))
		return
	}

	if err := h.svc.SetDefault(r.Context(), mediaFileID, trackID); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			respondErr(w, r, audiotrackerr.NotFound())
			return
		}
		respondErr(w, r, fmt.Errorf("set default audio track: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "default set"})
}
