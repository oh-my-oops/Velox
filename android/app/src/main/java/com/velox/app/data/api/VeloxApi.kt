package com.velox.app.data.api

import com.velox.app.data.dto.livetv.LiveChannelDto
import com.velox.app.data.dto.livetv.LiveGroupDto
import com.velox.app.data.dto.livetv.LiveProgramDto
import com.velox.app.data.dto.livetv.ToggleHiddenResponse
import com.velox.app.data.dto.music.CreateMusicPlaylistRequest
import com.velox.app.data.dto.music.HeadphoneDto
import com.velox.app.data.dto.music.HeadphoneProfileDto
import com.velox.app.data.dto.music.MusicAlbumDetailDto
import com.velox.app.data.dto.music.MusicAlbumDto
import com.velox.app.data.dto.music.MusicArtistDetailDto
import com.velox.app.data.dto.music.MusicArtistDto
import com.velox.app.data.dto.music.MusicLyricsResponse
import com.velox.app.data.dto.music.MusicPlaylistDetailDto
import com.velox.app.data.dto.music.MusicPlaylistDto
import com.velox.app.data.dto.music.MusicPlaylistTracksRequest
import com.velox.app.data.dto.music.MusicTrackDto
import com.velox.app.data.dto.music.RenameMusicPlaylistRequest
import com.velox.app.data.dto.music.ReorderMusicPlaylistRequest
import com.velox.app.data.model.*
import okhttp3.MultipartBody
import okhttp3.RequestBody
import retrofit2.Response
import retrofit2.http.*

interface VeloxApi {
    // Health check
    @GET("health")
    suspend fun healthCheck(): Response<MessageResponse>

    // Live TV
    @GET("livetv/groups")
    suspend fun getLiveTvGroups(): Response<DataWrapper<List<String>>>

    @GET("livetv/channels")
    suspend fun getLiveTvChannels(
        @Query("group") group: String? = null,
        @Query("limit") limit: Int = 200,
    ): Response<DataWrapper<List<LiveChannelDto>>>

    @GET("livetv/channels/recent")
    suspend fun getLiveTvRecentChannels(
        @Query("limit") limit: Int = 20,
    ): Response<DataWrapper<List<LiveChannelDto>>>

    @GET("livetv/channels/{id}")
    suspend fun getLiveTvChannel(@Path("id") channelId: Int): Response<DataWrapper<LiveChannelDto>>

    @GET("livetv/channels/{id}/epg")
    suspend fun getLiveTvEpg(@Path("id") channelId: Int): Response<DataWrapper<List<LiveProgramDto>>>

    @POST("livetv/channels/{id}/toggle-hidden")
    suspend fun toggleLiveTvChannelHidden(@Path("id") channelId: Int): Response<DataWrapper<ToggleHiddenResponse>>

    // Auth
    @POST("auth/login")
    suspend fun login(@Body request: LoginRequest): Response<DataWrapper<LoginResponse>>

    @POST("auth/refresh")
    suspend fun refreshToken(@Body request: RefreshRequest): Response<DataWrapper<RefreshResponse>>

    @POST("auth/logout")
    suspend fun logout(): Response<MessageResponse>

    @POST("auth/change-password")
    suspend fun changePassword(@Body request: ChangePasswordRequest): Response<MessageResponse>

    @GET("auth/me")
    suspend fun getMe(): Response<DataWrapper<UserDto>>

    @GET("auth/sessions")
    suspend fun getSessions(): Response<DataWrapper<List<SessionDto>>>

    @DELETE("auth/sessions/{id}")
    suspend fun revokeSession(@Path("id") sessionId: Int): Response<MessageResponse>

    // Media
    @GET("media")
    suspend fun getMediaList(
        @Query("type") type: String? = null,
        @Query("genre") genre: String? = null,
        @Query("year") year: String? = null,
        @Query("min_rating") minRating: Float? = null,
        @Query("sort") sort: String? = null,
        @Query("search") search: String? = null,
        @Query("library_id") libraryId: Int? = null,
        @Query("limit") limit: Int = 50,
        @Query("offset") offset: Int = 0,
        @Query("start_char") startChar: String? = null,
    ): Response<DataWrapper<List<MediaListItemDto>>>

    @GET("media/alphabet")
    suspend fun getMediaAlphabet(
        @Query("type") type: String? = null,
        @Query("genre") genre: String? = null,
        @Query("year") year: String? = null,
        @Query("library_id") libraryId: Int? = null,
    ): Response<DataWrapper<List<AlphabetCountDto>>>

    @GET("media/{id}")
    suspend fun getMedia(@Path("id") mediaId: Int): Response<DataWrapper<MediaDto>>

    @GET("media/{id}/files")
    suspend fun getMediaWithFiles(@Path("id") mediaId: Int): Response<DataWrapper<MediaWithFilesDto>>

    @GET("media/{id}/credits")
    suspend fun getMediaCredits(@Path("id") mediaId: Int): Response<DataWrapper<CreditsDto>>

    // Series
    @GET("series")
    suspend fun getSeriesList(
        @Query("genre") genre: String? = null,
        @Query("year") year: String? = null,
        @Query("sort") sort: String? = null,
        @Query("search") search: String? = null,
        @Query("library_id") libraryId: Int? = null,
        @Query("limit") limit: Int = 50,
        @Query("offset") offset: Int = 0,
        @Query("start_char") startChar: String? = null,
    ): Response<DataWrapper<List<SeriesListItemDto>>>

    @GET("series/alphabet")
    suspend fun getSeriesAlphabet(
        @Query("genre") genre: String? = null,
        @Query("year") year: String? = null,
        @Query("library_id") libraryId: Int? = null,
    ): Response<DataWrapper<List<AlphabetCountDto>>>

    @GET("series/{id}")
    suspend fun getSeries(@Path("id") seriesId: Int): Response<DataWrapper<SeriesDto>>

    @GET("series/{id}/seasons")
    suspend fun getSeasons(@Path("id") seriesId: Int): Response<DataWrapper<List<SeasonDto>>>

    @GET("series/{seriesId}/seasons/{seasonId}/episodes")
    suspend fun getEpisodes(
        @Path("seriesId") seriesId: Int,
        @Path("seasonId") seasonId: Int,
    ): Response<DataWrapper<List<EpisodeDto>>>

    @GET("series/{id}/credits")
    suspend fun getSeriesCredits(@Path("id") seriesId: Int): Response<DataWrapper<CreditsDto>>

    // Browse / Libraries
    @GET("browse")
    suspend fun browse(
        @Query("library_id") libraryId: Int? = null,
        @Query("path") path: String? = null,
    ): Response<DataWrapper<BrowseResponse>>

    @GET("libraries")
    suspend fun getLibraries(): Response<DataWrapper<List<LibraryDto>>>

    @GET("genres")
    suspend fun getGenres(@Query("type") type: String? = null): Response<DataWrapper<List<GenreDto>>>

    @GET("search")
    suspend fun search(
        @Query("q") query: String,
        @Query("limit") limit: Int = 20,
    ): Response<DataWrapper<SearchResponse>>

    // Playback
    @POST("playback/{id}/info")
    suspend fun getPlaybackInfo(
        @Path("id") mediaId: Int,
        @Body request: PlaybackInfoRequest? = null,
    ): Response<DataWrapper<PlaybackInfoDto>>

    @POST("stream/{id}/url")
    suspend fun getStreamUrl(@Path("id") mediaId: Int): Response<DataWrapper<StreamUrlResponse>>

    // Profile
    @GET("profile")
    suspend fun getProfile(): Response<DataWrapper<UserDto>>

    @PATCH("profile")
    suspend fun updateProfile(@Body updates: Map<String, String>): Response<DataWrapper<UserDto>>

    @GET("profile/preferences")
    suspend fun getPreferences(): Response<DataWrapper<UserPreferencesDto>>

    @PUT("profile/preferences")
    suspend fun updatePreferences(@Body request: UpdatePreferencesRequest): Response<DataWrapper<UserPreferencesDto>>

    @GET("profile/progress/{mediaId}")
    suspend fun getProgress(@Path("mediaId") mediaId: Int): Response<DataWrapper<UserDataDto?>>

    @PUT("profile/progress/{mediaId}")
    suspend fun updateProgress(
        @Path("mediaId") mediaId: Int,
        @Body request: UpdateProgressRequest,
    ): Response<MessageResponse>

    @DELETE("profile/progress/{mediaId}/dismiss")
    suspend fun dismissProgress(@Path("mediaId") mediaId: Int): Response<MessageResponse>

    @GET("profile/favorites")
    suspend fun getFavorites(
        @Query("limit") limit: Int = 20,
        @Query("offset") offset: Int = 0,
    ): Response<DataWrapper<List<MediaListItemDto>>>

    @POST("profile/favorites/{mediaId}")
    suspend fun toggleFavorite(@Path("mediaId") mediaId: Int): Response<DataWrapper<ToggleFavoriteResponse>>

    @GET("profile/recently-watched")
    suspend fun getRecentlyWatched(
        @Query("limit") limit: Int = 20,
    ): Response<DataWrapper<List<MediaListItemDto>>>

    @GET("profile/continue-watching")
    suspend fun getContinueWatching(
        @Query("limit") limit: Int = 20,
    ): Response<DataWrapper<List<ContinueWatchingItemDto>>>

    @GET("profile/next-up")
    suspend fun getNextUp(
        @Query("limit") limit: Int = 20,
    ): Response<DataWrapper<List<NextUpItemDto>>>

    // Notifications
    @GET("notifications")
    suspend fun getNotifications(
        @Query("limit") limit: Int = 50,
        @Query("offset") offset: Int = 0,
    ): Response<DataWrapper<NotificationListResponse>>

    @PATCH("notifications/read")
    suspend fun markNotificationsRead(
        @Body request: MarkReadRequest,
    ): Response<MessageResponse>

    @PATCH("notifications/read-all")
    suspend fun markAllNotificationsRead(): Response<MessageResponse>

    @POST("notifications/delete")
    suspend fun deleteNotifications(
        @Body request: DeleteNotificationsRequest,
    ): Response<MessageResponse>

    @GET("notifications/unread-count")
    suspend fun getUnreadCount(): Response<DataWrapper<UnreadCountResponse>>

    // Media Metadata
    @GET("media/{id}/genres")
    suspend fun getMediaGenres(
        @Path("id") mediaId: Int,
    ): Response<DataWrapper<List<GenreDto>>>

    @GET("media/{id}/cinema")
    suspend fun getMediaCinema(
        @Path("id") mediaId: Int,
    ): Response<DataWrapper<CinemaDto>>

    @POST("media/{id}/refresh")
    suspend fun refreshMediaMetadata(
        @Path("id") mediaId: Int,
    ): Response<MessageResponse>

    @POST("media/{id}/cloud-probe")
    suspend fun cloudProbeMedia(
        @Path("id") mediaId: Int,
    ): Response<DataWrapper<Any>>

    @PATCH("media/{id}/metadata")
    suspend fun updateMediaMetadata(
        @Path("id") mediaId: Int,
        @Body request: UpdateMetadataRequest,
    ): Response<DataWrapper<MediaDto>>

    @POST("media/{id}/images")
    suspend fun updateMediaImages(
        @Path("id") mediaId: Int,
        @Body request: UpdateImagesRequest,
    ): Response<MessageResponse>

    // Series Metadata
    @GET("series/{id}/genres")
    suspend fun getSeriesGenres(
        @Path("id") seriesId: Int,
    ): Response<DataWrapper<List<GenreDto>>>

    @GET("series/{id}/cinema")
    suspend fun getSeriesCinema(
        @Path("id") seriesId: Int,
    ): Response<DataWrapper<CinemaDto>>

    @GET("admin/server")
    suspend fun getServerInfo(): Response<DataWrapper<ServerInfoDto>>

    @GET("app-versions/latest")
    suspend fun getLatestAppVersion(
        @Query("platform") platform: String = "android"
    ): Response<AppVersionDto>

    @GET("admin/stats/libraries")
    suspend fun getLibraryStats(): Response<DataWrapper<List<LibraryStatsDto>>>

    // Admin - Libraries
    @POST("libraries")
    suspend fun createLibrary(
        @Body request: CreateLibraryRequest,
    ): Response<DataWrapper<LibraryDto>>

    @PUT("admin/libraries/{id}")
    suspend fun updateLibrary(
        @Path("id") libraryId: Int,
        @Body request: UpdateLibraryRequest,
    ): Response<DataWrapper<LibraryDto>>

    @DELETE("libraries/{id}")
    suspend fun deleteLibrary(
        @Path("id") libraryId: Int,
    ): Response<MessageResponse>

    @POST("libraries/{id}/scan")
    suspend fun scanLibrary(
        @Path("id") libraryId: Int,
        @Query("force") force: Boolean? = null,
    ): Response<MessageResponse>

    // Admin - Users
    @GET("users")
    suspend fun getAdminUsers(): Response<DataWrapper<List<AdminUserDto>>>

    @POST("users")
    suspend fun createUser(
        @Body request: CreateUserRequest,
    ): Response<DataWrapper<AdminUserDto>>

    @PATCH("users/{id}")
    suspend fun updateUser(
        @Path("id") userId: Int,
        @Body request: UpdateUserRequest,
    ): Response<DataWrapper<AdminUserDto>>

    @PUT("users/{id}/password")
    suspend fun resetUserPassword(
        @Path("id") userId: Int,
        @Body request: ResetPasswordRequest,
    ): Response<MessageResponse>

    @DELETE("users/{id}")
    suspend fun deleteUser(
        @Path("id") userId: Int,
    ): Response<MessageResponse>

    // Admin - Activity
    @GET("admin/activity")
    suspend fun getAdminActivity(
        @Query("limit") limit: Int = 50,
        @Query("offset") offset: Int = 0,
    ): Response<DataWrapper<List<ActivityLogDto>>>

    // Admin - Tasks
    @GET("admin/tasks")
    suspend fun getTasks(): Response<DataWrapper<List<TaskDto>>>

    @POST("admin/tasks/{name}/run")
    suspend fun runTask(
        @Path("name") name: String,
    ): Response<MessageResponse>

    @PATCH("admin/tasks/{name}")
    suspend fun updateTaskInterval(
        @Path("name") name: String,
        @Body request: UpdateTaskIntervalRequest,
    ): Response<MessageResponse>

    // Admin - Webhooks
    @GET("admin/webhooks")
    suspend fun getWebhooks(): Response<DataWrapper<List<WebhookDto>>>

    @POST("admin/webhooks")
    suspend fun createWebhook(
        @Body request: CreateWebhookRequest,
    ): Response<DataWrapper<WebhookDto>>

    @PUT("admin/webhooks/{id}")
    suspend fun updateWebhook(
        @Path("id") webhookId: Int,
        @Body request: UpdateWebhookRequest,
    ): Response<DataWrapper<WebhookDto>>

    @DELETE("admin/webhooks/{id}")
    suspend fun deleteWebhook(
        @Path("id") webhookId: Int,
    ): Response<MessageResponse>

    @POST("admin/webhooks/{id}/test")
    suspend fun testWebhook(
        @Path("id") webhookId: Int,
    ): Response<DataWrapper<WebhookTestResponse>>

    // Admin - Settings
    @GET("admin/settings")
    suspend fun getAdminSettings(): Response<DataWrapper<AdminSettingsDto>>

    @PUT("admin/settings")
    suspend fun updateAdminSettings(
        @Body request: UpdateAdminSettingsRequest,
    ): Response<DataWrapper<AdminSettingsDto>>

    // Provider Settings
    @GET("admin/settings/{provider}")
    suspend fun getProviderSettings(@Path("provider") provider: String): Response<DataWrapper<ProviderSettingsDto>>

    @PUT("admin/settings/{provider}")
    suspend fun updateProviderSettings(
        @Path("provider") provider: String,
        @Body request: UpdateProviderRequest,
    ): Response<DataWrapper<ProviderSettingsDto>>

    // OpenSubtitles Settings
    @GET("admin/settings/opensubtitles")
    suspend fun getOpenSubsSettings(): Response<DataWrapper<OpenSubsSettingsDto>>

    @PUT("admin/settings/opensubtitles")
    suspend fun updateOpenSubsSettings(
        @Body request: UpdateOpenSubsRequest,
    ): Response<DataWrapper<OpenSubsSettingsDto>>

    @GET("admin/settings/ai-translation")
    suspend fun getAITranslationSettings(): Response<DataWrapper<AITranslationSettingsDto>>

    @PUT("admin/settings/ai-translation")
    suspend fun updateAITranslationSettings(
        @Body request: UpdateAITranslationRequest,
    ): Response<DataWrapper<AITranslationSettingsDto>>

    // Auto-Subtitle Settings
    @GET("admin/settings/auto-subtitles")
    suspend fun getAutoSubSettings(): Response<DataWrapper<AutoSubSettingsDto>>

    @PUT("admin/settings/auto-subtitles")
    suspend fun updateAutoSubSettings(
        @Body request: UpdateAutoSubRequest,
    ): Response<DataWrapper<AutoSubSettingsDto>>

    @GET("admin/settings/auto-translate")
    suspend fun getAutoTranslateSettings(): Response<DataWrapper<AutoTranslateSettingsDto>>

    @PUT("admin/settings/auto-translate")
    suspend fun updateAutoTranslateSettings(
        @Body request: UpdateAutoTranslateRequest,
    ): Response<DataWrapper<AutoTranslateSettingsDto>>

    // Playback Settings
    @GET("admin/settings/playback")
    suspend fun getPlaybackSettings(): Response<DataWrapper<PlaybackSettingsDto>>

    @PUT("admin/settings/playback")
    suspend fun updatePlaybackSettings(
        @Body request: UpdatePlaybackRequest,
    ): Response<DataWrapper<PlaybackSettingsDto>>

    // Cinema Settings
    @GET("admin/settings/cinema")
    suspend fun getCinemaSettings(): Response<DataWrapper<CinemaSettingsDto>>

    @PUT("admin/settings/cinema")
    suspend fun updateCinemaSettings(
        @Body request: UpdateCinemaRequest,
    ): Response<DataWrapper<CinemaSettingsDto>>

    // Pre-transcode Settings & Logic
    @GET("admin/settings/pretranscode")
    suspend fun getPretranscodeSettings(): Response<DataWrapper<PretranscodeSettingsDto>>

    @PUT("admin/settings/pretranscode")
    suspend fun updatePretranscodeSettings(
        @Body request: UpdatePretranscodeRequest,
    ): Response<DataWrapper<PretranscodeSettingsDto>>

    // Admin Markers Dashboard
    @GET("admin/markers/stats")
    suspend fun getMarkerStats(): Response<DataWrapper<MarkerStatsDto>>

    @POST("admin/markers/backfill")
    suspend fun startMarkerBackfill(
        @Body request: BackfillMarkersRequest,
    ): Response<DataWrapper<BackfillResultDto>>

    @GET("admin/pretranscode/status")
    suspend fun getPretranscodeStatus(): Response<DataWrapper<PretranscodeStatusDto>>

    @GET("admin/pretranscode/profiles")
    suspend fun getPretranscodeProfiles(): Response<DataWrapper<List<PretranscodeProfileDto>>>

    @PUT("admin/pretranscode/profiles/{id}")
    suspend fun togglePretranscodeProfile(
        @Path("id") id: Int,
        @Body request: Map<String, Boolean>,
    ): Response<DataWrapper<Any>>

    @GET("admin/pretranscode/estimate")
    suspend fun getPretranscodeEstimate(
        @Query("library_id") libraryId: Int,
    ): Response<DataWrapper<StorageEstimateDto>>

    @POST("admin/pretranscode/start")
    suspend fun startPretranscode(): Response<DataWrapper<Any>>

    @POST("admin/pretranscode/stop")
    suspend fun stopPretranscode(): Response<DataWrapper<Any>>

    @POST("admin/pretranscode/resume")
    suspend fun resumePretranscode(): Response<DataWrapper<Any>>

    @POST("admin/pretranscode/cleanup-files")
    suspend fun cleanupPretranscodeFiles(): Response<DataWrapper<Any>>

    // Metadata Refresh
    @POST("admin/metadata/refresh-ratings")
    suspend fun refreshAllMetadata(): Response<DataWrapper<Map<String, Int>>>

    // Subtitles - Search
    // query is optional: null lets the server derive one from the media's own
    // metadata, a value overrides it along with the imdb/tmdb/season filters.
    @GET("media/{id}/subtitles/search")
    suspend fun searchSubtitles(
        @Path("id") mediaId: Int,
        @Query("lang") lang: String,
        @Query("q") query: String? = null,
    ): Response<DataWrapper<List<SubtitleSearchResultDto>>>

    // Subtitles - Download
    @POST("media/{id}/subtitles/download")
    suspend fun downloadSubtitle(
        @Path("id") mediaId: Int,
        @Body request: SubtitleDownloadRequest,
    ): Response<DataWrapper<SubtitleDto>>

    @POST("media/{id}/subtitles/auto-download")
    suspend fun autoDownloadSubtitle(
        @Path("id") mediaId: Int,
    ): Response<DataWrapper<Any>>

    // Subtitles - Upload (multipart). The uploaded subtitle is private to the
    // uploading user unless is_shared is sent, which publishes it to everyone.
    @Multipart
    @POST("media/{id}/subtitles/upload")
    suspend fun uploadSubtitle(
        @Path("id") mediaId: Int,
        @Part file: MultipartBody.Part,
        @Part("language") language: RequestBody,
        @Part("title") title: RequestBody? = null,
        @Part("is_shared") isShared: RequestBody? = null,
    ): Response<DataWrapper<SubtitleDto>>

    // Subtitles - Delete. The server decides who may: admins anything, everyone
    // else only their own upload.
    //
    // MessageResponse, like every other DELETE here. Not DataWrapper<Any>: the
    // converter is built when Retrofit creates this proxy, and kotlinx.serialization
    // has no serializer for Any, so that fails before a request is ever sent. The
    // server answers 204 with no body, so nothing is decoded either way.
    @DELETE("subtitles/{id}")
    suspend fun deleteSubtitle(
        @Path("id") subtitleId: Int,
    ): Response<MessageResponse>

    // Subtitles - Translate
    @POST("subtitles/{id}/translate")
    suspend fun translateSubtitle(
        @Path("id") subtitleId: Int,
        @Body request: TranslateSubtitleRequest,
    ): Response<DataWrapper<SubtitleDto>>

    // Downloads
    @POST("media/{id}/download")
    suspend fun startDownload(@Path("id") mediaId: Int): Response<DataWrapper<Any>>

    @POST("series/{id}/download")
    suspend fun startSeriesDownload(@Path("id") seriesId: Int): Response<DataWrapper<Any>>

    @DELETE("media/{id}/download")
    suspend fun deleteDownload(@Path("id") mediaId: Int): Response<MessageResponse>

    @DELETE("series/{id}/download")
    suspend fun deleteSeriesDownload(@Path("id") seriesId: Int): Response<MessageResponse>

    // Subtitles - Serve Raw Content
    @GET("media-files/{fileId}/subtitles/{subId}/serve")
    suspend fun getSubtitleContent(
        @Path("fileId") fileId: Int,
        @Path("subId") subId: Int,
    ): Response<okhttp3.ResponseBody>

    // Music
    @GET("music/albums")
    suspend fun getMusicAlbums(
        @Query("search") search: String? = null,
        @Query("sort") sort: String? = null,
        @Query("limit") limit: Int,
        @Query("offset") offset: Int,
        @Query("quality") quality: String? = null,
    ): Response<DataWrapper<List<MusicAlbumDto>>>

    @GET("music/albums/{id}")
    suspend fun getMusicAlbum(@Path("id") albumId: Long): Response<DataWrapper<MusicAlbumDetailDto>>

    @GET("music/artists")
    suspend fun getMusicArtists(
        @Query("search") search: String? = null,
        @Query("sort") sort: String? = null,
        @Query("limit") limit: Int,
        @Query("offset") offset: Int,
    ): Response<DataWrapper<List<MusicArtistDto>>>

    @GET("music/artists/{id}")
    suspend fun getMusicArtist(@Path("id") artistId: Long): Response<DataWrapper<MusicArtistDetailDto>>

    @GET("music/tracks")
    suspend fun getMusicTracks(
        @Query("search") search: String? = null,
        @Query("sort") sort: String? = null,
        @Query("artist_id") artistId: Long? = null,
        @Query("limit") limit: Int,
        @Query("offset") offset: Int,
        @Query("quality") quality: String? = null,
    ): Response<DataWrapper<List<MusicTrackDto>>>

    @GET("music/tracks/{id}/lyrics")
    suspend fun getMusicLyrics(@Path("id") trackId: Long): Response<MusicLyricsResponse>

    @POST("music/tracks/{id}/plays")
    suspend fun recordMusicPlay(@Path("id") trackId: Long): Response<MessageResponse>

    @DELETE("music/plays")
    suspend fun clearMusicPlays(): Response<MessageResponse>

    @GET("music/autoeq")
    suspend fun searchHeadphones(@Query("search") search: String): Response<DataWrapper<List<HeadphoneDto>>>

    @GET("music/autoeq/profile")
    suspend fun getHeadphoneProfile(@Query("path") path: String): Response<DataWrapper<HeadphoneProfileDto>>

    @GET("music/playlists")
    suspend fun getMusicPlaylists(): Response<DataWrapper<List<MusicPlaylistDto>>>

    @POST("music/playlists")
    suspend fun createMusicPlaylist(@Body request: CreateMusicPlaylistRequest): Response<DataWrapper<MusicPlaylistDto>>

    @GET("music/playlists/{id}")
    suspend fun getMusicPlaylist(@Path("id") playlistId: Long): Response<DataWrapper<MusicPlaylistDetailDto>>

    @PATCH("music/playlists/{id}")
    suspend fun renameMusicPlaylist(
        @Path("id") playlistId: Long,
        @Body request: RenameMusicPlaylistRequest,
    ): Response<MessageResponse>

    @DELETE("music/playlists/{id}")
    suspend fun deleteMusicPlaylist(@Path("id") playlistId: Long): Response<MessageResponse>

    @POST("music/playlists/{id}/tracks")
    suspend fun addMusicPlaylistTracks(
        @Path("id") playlistId: Long,
        @Body request: MusicPlaylistTracksRequest,
    ): Response<MessageResponse>

    @PUT("music/playlists/{id}/tracks")
    suspend fun reorderMusicPlaylist(
        @Path("id") playlistId: Long,
        @Body request: ReorderMusicPlaylistRequest,
    ): Response<MessageResponse>

    @DELETE("music/playlists/{id}/tracks/{itemId}")
    suspend fun removeMusicPlaylistItem(
        @Path("id") playlistId: Long,
        @Path("itemId") itemId: Long,
    ): Response<MessageResponse>
}
