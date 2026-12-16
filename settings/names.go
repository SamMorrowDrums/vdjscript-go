// Code generated from the structure of a VirtualDJ 2026 settings.xml (names
// and categories only, never values). DO NOT EDIT.

package settings

// Option names by category. Installations can contain names not listed here; any Name works.
const (
	// automation
	AutoBPMMatch                   Name = "autoBPMMatch"
	AutoPitchLock                  Name = "autoPitchLock"
	AutoGain                       Name = "autoGain"
	AutoKey                        Name = "autoKey"
	AutoCue                        Name = "autoCue"
	SmartPlay                      Name = "smartPlay"
	SmartPlayLimitPitchRange       Name = "smartPlayLimitPitchRange"
	SmartCue                       Name = "smartCue"
	SmartLoop                      Name = "smartLoop"
	AutoBpmStabilizer              Name = "autoBpmStabilizer"
	AutoBpmStabilizerKeepBpmOnExit Name = "autoBpmStabilizerKeepBpmOnExit"
	AutoBpmStabilizerMaxRange      Name = "autoBpmStabilizerMaxRange"
	QuantizeLoop                   Name = "quantizeLoop"
	QuantizeSetCue                 Name = "quantizeSetCue"
	QuantizeScratch                Name = "quantizeScratch"
	GlobalQuantize                 Name = "globalQuantize"
	SmartScratch                   Name = "smartScratch"
	CueLoopAutoSync                Name = "cueLoopAutoSync"
	ResetPitchOnLoad               Name = "resetPitchOnLoad"
	ResetEqOnLoad                  Name = "resetEqOnLoad"
	ResetStemsOnLoad               Name = "resetStemsOnLoad"
	ResetFXOnLoad                  Name = "resetFXOnLoad"
	ResetKeyOnLoad                 Name = "resetKeyOnLoad"
	ResetGainOnLoad                Name = "resetGainOnLoad"
	AutoHeadphones                 Name = "autoHeadphones"
	PflOnSelect                    Name = "pflOnSelect"
	KeyMatching                    Name = "keyMatching"
	// controls
	PlayMode                 Name = "playMode"
	CueMode                  Name = "cueMode"
	HotcueMode               Name = "hotcueMode"
	UpdateHotCueOnCueCombo   Name = "updateHotCueOnCueCombo"
	HotcueSavesLoop          Name = "hotcueSavesLoop"
	LoopBackMode             Name = "loopBackMode"
	LoopAutoMove             Name = "loopAutoMove"
	LoopDefault              Name = "loopDefault"
	LoopRollDefault          Name = "loopRollDefault"
	Beatjump                 Name = "beatjump"
	KeepPlayingPastEnd       Name = "keepPlayingPastEnd"
	KeepPlayStatusOnLoadSong Name = "keepPlayStatusOnLoadSong"
	EqMode                   Name = "eqMode"
	DefaultStemsEqMode       Name = "defaultStemsEqMode"
	EqModeDual               Name = "eqModeDual"
	StemsBleedMuteVocal      Name = "stemsBleedMuteVocal"
	StemsBleedMuteInstru     Name = "stemsBleedMuteInstru"
	StemsBleedOnlyVocal      Name = "stemsBleedOnlyVocal"
	StemsBleedOnlyInstru     Name = "stemsBleedOnlyInstru"
	StemsSplitLeftRight      Name = "stemsSplitLeftRight"
	VinylMode                Name = "vinylMode"
	MasterTempo              Name = "masterTempo"
	PitchRange               Name = "pitchRange"
	AutoPitchRange           Name = "autoPitchRange"
	PitchResetSpeed          Name = "pitchResetSpeed"
	FaderStart               Name = "faderStart"
	FaderStartStop           Name = "faderStartStop"
	CrossfaderCurve          Name = "crossfaderCurve"
	CrossfaderDisable        Name = "crossfaderDisable"
	CrossfaderCustom         Name = "crossfaderCustom"
	CrossfaderHamster        Name = "crossfaderHamster"
	LevelfaderHamster        Name = "levelfaderHamster"
	Effects                  Name = "effects"
	FxLists                  Name = "fxLists"
	FxListsCurrent           Name = "fxListsCurrent"
	FxShowLegacyIgnore       Name = "fxShowLegacyIgnore"
	InternalPluginLocations  Name = "internalPluginLocations"
	MasterEffects            Name = "masterEffects"
	MixFx                    Name = "mixFx"
	PluginBanks              Name = "pluginBanks"
	PadsPagesOrder           Name = "padsPagesOrder"
	PadsPagesHidden          Name = "padsPagesHidden"
	SixteenPadsMode          Name = "sixteenPadsMode"
	PadsPagesChanged         Name = "padsPagesChanged"
	PadsSkinIndependent      Name = "padsSkinIndependent"
	LoopPadPage              Name = "loopPadPage"
	AutoSortCues             Name = "autoSortCues"
	AutoBpmTransitionLength  Name = "autoBpmTransitionLength"
	// skins
	SkinWaveformType                  Name = "skinWaveformType"
	SkinOverviewType                  Name = "skinOverviewType"
	SkinWaveformScratchType           Name = "skinWaveformScratchType"
	ColoredWaveforms                  Name = "coloredWaveforms"
	WaveUseFrequency                  Name = "waveUseFrequency"
	WaveGrayOnKill                    Name = "waveGrayOnKill"
	ShowLyrics                        Name = "showLyrics"
	LyricsWaveformSize                Name = "lyricsWaveformSize"
	GetLyrics                         Name = "getLyrics"
	WaveformCenter                    Name = "waveformCenter"
	SkinPlayheadShadow                Name = "skinPlayheadShadow"
	ShowGridLines                     Name = "showGridLines"
	ShowBpmChangesAbove               Name = "showBpmChangesAbove"
	BeatCounterRange                  Name = "beatCounterRange"
	RhythmZoom                        Name = "rhythmZoom"
	ScratchZoomVertical               Name = "scratchZoomVertical"
	RhythmZoomSaved                   Name = "rhythmZoomSaved"
	ScratchZoomSaved                  Name = "scratchZoomSaved"
	TouchScreenMode                   Name = "touchScreenMode"
	MultiTouchTwoFingerScroll         Name = "multiTouchTwoFingerScroll"
	OnScreenKeyboard                  Name = "onScreenKeyboard"
	KeyboardShowKeymapOverlay         Name = "keyboardShowKeymapOverlay"
	KeyboardKeymapOverlayOnStickyKeys Name = "keyboardKeymapOverlayOnStickyKeys"
	SkinEmptyButtons                  Name = "skinEmptyButtons"
	CustomButtons                     Name = "customButtons"
	Skin3FxLayout                     Name = "skin3FxLayout"
	Skin6FxLayout                     Name = "skin6FxLayout"
	VuMeter                           Name = "vuMeter"
	ClockDisplay                      Name = "clockDisplay"
	DateFormat                        Name = "dateFormat"
	CueDisplay                        Name = "cueDisplay"
	SavedLoopDisplay                  Name = "savedLoopDisplay"
	DisplayTime                       Name = "displayTime"
	KeyDisplay                        Name = "keyDisplay"
	CpuMeter                          Name = "cpuMeter"
	HideSongInfo                      Name = "hideSongInfo"
	Tooltip                           Name = "tooltip"
	TooltipDelay                      Name = "tooltipDelay"
	ShowCoverForDragDrop              Name = "showCoverForDragDrop"
	RPM                               Name = "RPM"
	DialogsColorTheme                 Name = "dialogsColorTheme"
	Cleartype                         Name = "cleartype"
	Maximized                         Name = "maximized"
	Skin                              Name = "skin"
	SkinPosition                      Name = "skinPosition"
	SkinWindows                       Name = "skinWindows"
	SkinPanels                        Name = "skinPanels"
	SkinTextzones                     Name = "skinTextzones"
	SkinSplitState                    Name = "skinSplitState"
	SkinRacks                         Name = "skinRacks"
	ColoredWaveformsDynamicStems      Name = "coloredWaveformsDynamicStems"
	// audio
	AudioAutoDetect            Name = "audioAutoDetect"
	ExclusiveAudioAccess       Name = "exclusiveAudioAccess"
	SplitHeadphones            Name = "splitHeadphones"
	EqualizerInHeadphones      Name = "equalizerInHeadphones"
	HeadphonesGain             Name = "headphonesGain"
	PrelistenOutput            Name = "prelistenOutput"
	BoothMicrophone            Name = "boothMicrophone"
	MicrophoneToMaster         Name = "microphoneToMaster"
	MetronomeVolume            Name = "metronomeVolume"
	GainSliderIncludesAutoGain Name = "gainSliderIncludesAutoGain"
	FaderCurve                 Name = "faderCurve"
	ZeroDB                     Name = "zeroDB"
	RampStartTime              Name = "rampStartTime"
	RampStopTime               Name = "rampStopTime"
	RampScratchTime            Name = "rampScratchTime"
	EqualizerFrequencySpread   Name = "equalizerFrequencySpread"
	EqualizerLowFrequency      Name = "equalizerLowFrequency"
	EqualizerMidFrequency      Name = "equalizerMidFrequency"
	EqualizerHighFrequency     Name = "equalizerHighFrequency"
	FilterDefaultResonance     Name = "filterDefaultResonance"
	FxProcessing               Name = "fxProcessing"
	// video
	UseVideoSkin                Name = "useVideoSkin"
	VideoSkin                   Name = "videoSkin"
	ShowVideoSkinOnPreview      Name = "showVideoSkinOnPreview"
	VideoLogo                   Name = "videoLogo"
	VideoLogoImage              Name = "videoLogoImage"
	VideoLogoSize               Name = "videoLogoSize"
	VideoLogoPosition           Name = "videoLogoPosition"
	VideoCrossfader             Name = "videoCrossfader"
	VideoVolumeLink             Name = "videoVolumeLink"
	VideoTransition             Name = "videoTransition"
	VideoTransitionList         Name = "videoTransitionList"
	VideoRandomTransition       Name = "videoRandomTransition"
	VideoFx                     Name = "videoFx"
	VideoAudioOnlyVisualisation Name = "videoAudioOnlyVisualisation"
	LetterBoxing                Name = "letterBoxing"
	VideoFPS                    Name = "videoFPS"
	VideoMicroFrames            Name = "videoMicroFrames"
	VideoResampleQuality        Name = "videoResampleQuality"
	VideoShaderQuality          Name = "videoShaderQuality"
	VideoUseDXVA                Name = "videoUseDXVA"
	VideoDriver                 Name = "videoDriver"
	VideoMaxMemory              Name = "videoMaxMemory"
	VideoDelay                  Name = "videoDelay"
	VideoWindowAlwaysOnTop      Name = "videoWindowAlwaysOnTop"
	VideoWindowPosition         Name = "videoWindowPosition"
	VideoCreateLinkOnDrop       Name = "videoCreateLinkOnDrop"
	StartVideoOnLoad            Name = "startVideoOnLoad"
	LyricsCensoredWords         Name = "lyricsCensoredWords"
	LyricsCensorMatching        Name = "lyricsCensorMatching"
	LyricsCensorVideo           Name = "lyricsCensorVideo"
	LyricsCensorAudio           Name = "lyricsCensorAudio"
	// karaoke
	KaraokeBackground       Name = "karaokeBackground"
	KaraokeBackgroundMusic  Name = "karaokeBackgroundMusic"
	KaraokeBackgroundImage  Name = "karaokeBackgroundImage"
	KaraokeBackgroundVolume Name = "karaokeBackgroundVolume"
	KaraokeVideoSkin        Name = "karaokeVideoSkin"
	KaraokeSkipSilence      Name = "karaokeSkipSilence"
	KaraokeAutoRemovePlayed Name = "karaokeAutoRemovePlayed"
	KaraokeDualDeck         Name = "karaokeDualDeck"
	// controllers
	MixerOrder                  Name = "mixerOrder"
	ControllerTakeoverMode      Name = "controllerTakeoverMode"
	ControllerTakeoverModePitch Name = "controllerTakeoverModePitch"
	TouchWheelBackspin          Name = "touchWheelBackspin"
	TouchWheelForwardspin       Name = "touchWheelForwardspin"
	TouchWheelSpinThreshold     Name = "touchWheelSpinThreshold"
	JogSensitivityScratch       Name = "jogSensitivityScratch"
	JogSensitivityCue           Name = "jogSensitivityCue"
	JogSensitivityBend          Name = "jogSensitivityBend"
	JogVibrationProtection      Name = "jogVibrationProtection"
	MotorWheelInstantPlay       Name = "motorWheelInstantPlay"
	MotorWheelInstantStop       Name = "motorWheelInstantStop"
	MotorWheelSmoothPercent     Name = "motorWheelSmoothPercent"
	MotorWheelLockTime          Name = "motorWheelLockTime"
	ControllerRefreshRate       Name = "controllerRefreshRate"
	ControllerWaveFormZoom      Name = "controllerWaveFormZoom"
	DisableBuiltInDefinitions   Name = "disableBuiltInDefinitions"
	CreateMidiLog               Name = "createMidiLog"
	MidiLogLevel                Name = "midiLogLevel"
	ShowControllersSubDevices   Name = "showControllersSubDevices"
	ControllersCustomization    Name = "controllersCustomization"
	DjcButtons                  Name = "djcButtons"
	ControllerState             Name = "controllerState"
	ControllerMenu              Name = "controllerMenu"
	// timecode
	TimecodeMode                  Name = "timecodeMode"
	TimecodeType                  Name = "timecodeType"
	TimecodeLeadInTime            Name = "timecodeLeadInTime"
	TimecodeAntiSkip              Name = "timecodeAntiSkip"
	TimecodeNeedleDropSync        Name = "timecodeNeedleDropSync"
	TimecodePitchSliderIgnoreBend Name = "timecodePitchSliderIgnoreBend"
	TimecodeSilence               Name = "timecodeSilence"
	TimecodeCalibrationVolume     Name = "timecodeCalibrationVolume"
	TimecodeCalibrationPhase      Name = "timecodeCalibrationPhase"
	// sampler
	SamplerBank                     Name = "samplerBank"
	SamplerTriggerMode              Name = "samplerTriggerMode"
	SamplerDefaultLoopMode          Name = "samplerDefaultLoopMode"
	SamplerForceNbColumns           Name = "samplerForceNbColumns"
	SamplerSpanAcrossDecks          Name = "samplerSpanAcrossDecks"
	SamplerExportLossless           Name = "samplerExportLossless"
	SamplerDontSaveSource           Name = "samplerDontSaveSource"
	SamplerRootFolder               Name = "samplerRootFolder"
	SamplerHideDefaultBanks         Name = "samplerHideDefaultBanks"
	SamplerHideLegacyBanks          Name = "samplerHideLegacyBanks"
	SamplerOutputDeck               Name = "samplerOutputDeck"
	SamplerApplyEffectsOnDeckOutput Name = "samplerApplyEffectsOnDeckOutput"
	SamplerVideoVolumeLink          Name = "samplerVideoVolumeLink"
	AutoSideview                    Name = "autoSideview"
	SamplerImageSize                Name = "samplerImageSize"
	SamplerHeadphones               Name = "samplerHeadphones"
	SamplerShowEffects              Name = "samplerShowEffects"
	SamplerShowWaveform             Name = "samplerShowWaveform"
	SamplerIndependentDeckBanks     Name = "samplerIndependentDeckBanks"
	SamplerRecordStemsPads          Name = "samplerRecordStemsPads"
	SamplerRecordLength             Name = "samplerRecordLength"
	ShoutoutStyle                   Name = "shoutoutStyle"
	ShoutoutVoice                   Name = "shoutoutVoice"
	ShoutoutOver                    Name = "shoutoutOver"
	// browser
	FileFormats                       Name = "fileFormats"
	RootFoldersLocation               Name = "rootFoldersLocation"
	BrowserShortcuts                  Name = "browserShortcuts"
	BrowserShortcutsIcons             Name = "browserShortcutsIcons"
	BrowserShortcutsCustomIconFile    Name = "browserShortcutsCustomIconFile"
	BrowserShortcutsDefaultIcon       Name = "browserShortcutsDefaultIcon"
	ITunesDatabaseFile                Name = "iTunesDatabaseFile"
	SeratoFolder                      Name = "seratoFolder"
	TraktorFolder                     Name = "traktorFolder"
	RekordboxFolder                   Name = "rekordboxFolder"
	ImportV7Databases                 Name = "importV7Databases"
	IgnoreDrives                      Name = "ignoreDrives"
	ReadOnly                          Name = "readOnly"
	SearchInFolder                    Name = "searchInFolder"
	SearchInDB                        Name = "searchInDB"
	SearchInContentUnlimited          Name = "searchInContentUnlimited"
	SearchInOnlineCatalogs            Name = "searchInOnlineCatalogs"
	FolderSearch                      Name = "folderSearch"
	FolderSearchOptions               Name = "folderSearchOptions"
	FolderSearchAdditionalListFolders Name = "folderSearchAdditionalListFolders"
	ContentUnlimitedWhenEmpty         Name = "ContentUnlimitedWhenEmpty"
	OnlineCatalogsWhenEmpty           Name = "OnlineCatalogsWhenEmpty"
	ContentUnlimitedCatalogs          Name = "ContentUnlimitedCatalogs"
	OnlineCatalogs                    Name = "OnlineCatalogs"
	OnlineCatalogsContentPreference   Name = "onlineCatalogsContentPreference"
	ShowMusic                         Name = "showMusic"
	ShowVideo                         Name = "showVideo"
	ShowKaraoke                       Name = "showKaraoke"
	SearchFields                      Name = "searchFields"
	BrowserColumns                    Name = "browserColumns"
	BrowserSort                       Name = "browserSort"
	BrowserGridColumns                Name = "browserGridColumns"
	InfoviewColumns                   Name = "infoviewColumns"
	ShowHorizontalSideList            Name = "showHorizontalSideList"
	LockFolderOrder                   Name = "lockFolderOrder"
	KeepSortOrder                     Name = "keepSortOrder"
	RememberRecurse                   Name = "rememberRecurse"
	BrowserSearchByFirstLetter        Name = "browserSearchByFirstLetter"
	LastSelectedFolder                Name = "lastSelectedFolder"
	CoverFlow                         Name = "coverFlow"
	LastTrackListDate                 Name = "lastTrackListDate"
	HistoryDelay                      Name = "historyDelay"
	WriteHistory                      Name = "writeHistory"
	PrelistenVisible                  Name = "prelistenVisible"
	PrelistenStopOnChange             Name = "prelistenStopOnChange"
	PrelistenStartPos                 Name = "prelistenStartPos"
	AutoSearchDB                      Name = "autoSearchDB"
	ShowZipKaraoke                    Name = "showZipKaraoke"
	ShowM3UAsFolders                  Name = "showM3UAsFolders"
	FontSize                          Name = "fontSize"
	BrowserPadding                    Name = "browserPadding"
	BrowserBPMDigits                  Name = "browserBPMDigits"
	SavePlaylist                      Name = "savePlaylist"
	SaveUnplayedToSidelist            Name = "saveUnplayedToSidelist"
	RemovePlayedFromSidelist          Name = "removePlayedFromSidelist"
	BrowserTextFit                    Name = "browserTextFit"
	TracklistFormat                   Name = "tracklistFormat"
	ShellIcons                        Name = "shellIcons"
	SideviewShortcuts                 Name = "sideviewShortcuts"
	SideViewShortcutsHidden           Name = "sideViewShortcutsHidden"
	SideView                          Name = "sideView"
	GridView                          Name = "gridView"
	TriggerPadView                    Name = "triggerPadView"
	SideViewReco                      Name = "sideViewReco"
	RemixesViewProvider               Name = "RemixesViewProvider"
	LiveFeedbackProviders             Name = "liveFeedbackProviders"
	LogUnsuccessfulSearches           Name = "logUnsuccessfulSearches"
	Shazam                            Name = "shazam"
	ChartsCountry                     Name = "chartsCountry"
	FilterFolderSplitGenreBySlash     Name = "filterFolderSplitGenreBySlash"
	BrowserAutoZoom                   Name = "browserAutoZoom"
	BrowserFontSizeButtons            Name = "browserFontSizeButtons"
	BrowserPreviousFoldersButton      Name = "browserPreviousFoldersButton"
	BrowserDaysSongsAreNew            Name = "browserDaysSongsAreNew"
	BrowserShowSideviewInLists        Name = "browserShowSideviewInLists"
	DisableHotplugForNewLists         Name = "disableHotplugForNewLists"
	DisableDuplicateForNewLists       Name = "disableDuplicateForNewLists"
	BrowserAutoExportM3U              Name = "browserAutoExportM3U"
	BrowserShowLegacyM3UPlaylists     Name = "browserShowLegacyM3UPlaylists"
	BrowserAutoOpenNewDrive           Name = "browserAutoOpenNewDrive"
	CdjExportStemsConfig              Name = "cdjExportStemsConfig"
	CdjExportStems                    Name = "cdjExportStems"
	CdjExportCompatibility            Name = "cdjExportCompatibility"
	CdjExportShowAllDrives            Name = "cdjExportShowAllDrives"
	CdjExportAutoSyncCues             Name = "cdjExportAutoSyncCues"
	CdjExportCuesAsMemoryPoints       Name = "cdjExportCuesAsMemoryPoints"
	QuickFilters                      Name = "quickFilters"
	ColorRules                        Name = "colorRules"
	User1FieldName                    Name = "user1FieldName"
	User2FieldName                    Name = "user2FieldName"
	FavoriteGenres                    Name = "favoriteGenres"
	FavoriteTags1                     Name = "favoriteTags1"
	FavoriteTags2                     Name = "favoriteTags2"
	GridViewMaxColumns                Name = "gridViewMaxColumns"
	// tags
	GetTagsAuto                  Name = "getTagsAuto"
	SetTagsAuto                  Name = "setTagsAuto"
	CoverDownload                Name = "coverDownload"
	GetTitleFromTags             Name = "getTitleFromTags"
	GetRatingFromTags            Name = "getRatingFromTags"
	GetCommentFromTags           Name = "getCommentFromTags"
	GetCuesFromTags              Name = "getCuesFromTags"
	GetTagFromZip                Name = "getTagFromZip"
	GetRemixWhenParsingFilenames Name = "getRemixWhenParsingFilenames"
	UseKeyFromTag                Name = "useKeyFromTag"
	CleanTagsInDeckDisplay       Name = "cleanTagsInDeckDisplay"
	FolderTreeDoubleClick        Name = "folderTreeDoubleClick"
	// automix
	AutomixMode             Name = "automixMode"
	FadeLength              Name = "fadeLength"
	AutomixRepeat           Name = "automixRepeat"
	AutomixAutoRemovePlayed Name = "automixAutoRemovePlayed"
	AutomixDualDeck         Name = "automixDualDeck"
	AutoMixBeatMatchOnFade  Name = "autoMixBeatMatchOnFade"
	AutomixSkipLength       Name = "automixSkipLength"
	AutomixMaxLength        Name = "automixMaxLength"
	AutomixDoubleClick      Name = "automixDoubleClick"
	AutomixTempoMode        Name = "automixTempoMode"
	// internet
	InternetProxyURL          Name = "internetProxyURL"
	InternetProxyPort         Name = "internetProxyPort"
	InternetProxyUsername     Name = "internetProxyUsername"
	InternetProxyPassword     Name = "internetProxyPassword"
	InternetLogin             Name = "internetLogin"
	StayLoggedIn              Name = "stayLoggedIn"
	DontLogin                 Name = "dontLogin"
	OneTimeMsg                Name = "oneTimeMsg"
	CheckUpdates              Name = "checkUpdates"
	EarlyAccessUpdates        Name = "earlyAccessUpdates"
	SendHistory               Name = "sendHistory"
	SendAnonymousStats        Name = "sendAnonymousStats"
	AutoRefreshDRM            Name = "autoRefreshDRM"
	LiveFeedback              Name = "liveFeedback"
	LiveFeedbackUseBpm        Name = "liveFeedbackUseBpm"
	UsageStats                Name = "usageStats"
	NetsearchVideoQuality     Name = "netsearchVideoQuality"
	NetsearchAudioQuality     Name = "netsearchAudioQuality"
	XiamiLogin                Name = "xiamiLogin"
	DeezerAccessCode          Name = "deezerAccessCode"
	DeezerLoginStatus         Name = "deezerLoginStatus"
	SoundcloudRefreshCode     Name = "soundcloudRefreshCode"
	SoundcloudAccessCode2     Name = "soundcloudAccessCode2"
	TidalRefreshCode          Name = "tidalRefreshCode"
	TidalAccessCode2          Name = "tidalAccessCode2"
	GdriveRefreshCode         Name = "gdriveRefreshCode"
	DropboxRefreshCode        Name = "dropboxRefreshCode"
	OnedriveRefreshCode       Name = "onedriveRefreshCode"
	IcloudRefreshCode         Name = "icloudRefreshCode"
	CloudDriveEngine          Name = "cloudDriveEngine"
	CloudDriveSynchronization Name = "cloudDriveSynchronization"
	CloudDriveFullAccess      Name = "cloudDriveFullAccess"
	CloudDriveSync            Name = "cloudDriveSync"
	CloudDrivePauseSync       Name = "cloudDrivePauseSync"
	IRemote                   Name = "iRemote"
	IRemoteList               Name = "iRemoteList"
	IRemoteDefaultPort        Name = "iRemoteDefaultPort"
	VdjRemoteDevices          Name = "vdjRemoteDevices"
	VdjRemoteIPs              Name = "vdjRemoteIPs"
	Os2l                      Name = "os2l"
	Os2lDirectIp              Name = "os2lDirectIp"
	Os2lBeatOffset            Name = "os2lBeatOffset"
	OscPort                   Name = "oscPort"
	OscPortBack               Name = "oscPortBack"
	OscInitSubscribe          Name = "oscInitSubscribe"
	AskTheDJMonitoring        Name = "askTheDJMonitoring"
	AskTheDJFrequency         Name = "askTheDJFrequency"
	SpotifyAudioQuality       Name = "spotifyAudioQuality"
	SpotifySharedPlaylists    Name = "spotifySharedPlaylists"
	Sprftk                    Name = "sprftk"
	// record
	RecordFile                      Name = "recordFile"
	RecordFormat                    Name = "recordFormat"
	RecordQuality                   Name = "recordQuality"
	RecordAutoStart                 Name = "recordAutoStart"
	RecordWaitForSound              Name = "recordWaitForSound"
	RecordPauseOnSilence            Name = "recordPauseOnSilence"
	RecordOverwrite                 Name = "recordOverwrite"
	RecordAutoSplit                 Name = "recordAutoSplit"
	RecordWriteCueFile              Name = "recordWriteCueFile"
	RecordVideoResolution           Name = "recordVideoResolution"
	RecordVideoHardwareAcceleration Name = "recordVideoHardwareAcceleration"
	RecordMicrophone                Name = "recordMicrophone"
	RecordBitDepth                  Name = "recordBitDepth"
	RecordVideoFps                  Name = "recordVideoFps"
	RecordVideoCodec                Name = "recordVideoCodec"
	// broadcast
	BroadcastMode               Name = "broadcastMode"
	BroadcastVideoQuality       Name = "broadcastVideoQuality"
	BroadcastVideoQualityCustom Name = "broadcastVideoQualityCustom"
	BroadcastServer             Name = "broadcastServer"
	BroadcastDirectFormat       Name = "broadcastDirectFormat"
	BroadcastDirectPort         Name = "broadcastDirectPort"
	BroadcastDirectQuality      Name = "broadcastDirectQuality"
	BroadcastDirectMaxClients   Name = "broadcastDirectMaxClients"
	BroadcastDirectName         Name = "broadcastDirectName"
	BroadcastSongInfo           Name = "broadcastSongInfo"
	BroadcastSongInfoFormat     Name = "broadcastSongInfoFormat"
	PodcastName                 Name = "podcastName"
	BroadcastVideoProvider      Name = "broadcastVideoProvider"
	BroadcastVideoURL           Name = "broadcastVideoURL"
	BroadcastVideoKey           Name = "broadcastVideoKey"
	// options
	Language                      Name = "language"
	LoadSecurity                  Name = "loadSecurity"
	EndOfSongWarning              Name = "endOfSongWarning"
	AutoDiscMarker                Name = "autoDiscMarker"
	SandboxSplitHeadphones        Name = "sandboxSplitHeadphones"
	SandboxPreviewOnly            Name = "sandboxPreviewOnly"
	VDJScriptGlobalVariables      Name = "VDJScriptGlobalVariables"
	CrashGuard                    Name = "crashGuard"
	CrashReportLevel              Name = "crashReportLevel"
	PoiEditorShowAll              Name = "poiEditorShowAll"
	PoiEditorSnap                 Name = "poiEditorSnap"
	Database                      Name = "database"
	LastUsedBuild                 Name = "lastUsedBuild"
	LastUse                       Name = "lastUse"
	Timestamp                     Name = "timestamp"
	Guid                          Name = "guid"
	NonColoredPoi                 Name = "nonColoredPoi"
	ColorPicker                   Name = "colorPicker"
	ColorPickersystemCustom       Name = "colorPickersystemCustom"
	LightShowProgram              Name = "lightShowProgram"
	SettingPage                   Name = "settingPage"
	ShowTutorials                 Name = "showTutorials"
	ShopDemoMode                  Name = "shopDemoMode"
	DontShowAgain                 Name = "dontShowAgain"
	AutoUpdateFailedCount         Name = "autoUpdateFailedCount"
	AutoUpdateFailedSvn           Name = "autoUpdateFailedSvn"
	AutoUpdateFailedTime          Name = "autoUpdateFailedTime"
	VstFxFolder                   Name = "vstFxFolder"
	ShowTipOfTheDay               Name = "showTipOfTheDay"
	TipOfTheDayAlreadySeen        Name = "tipOfTheDayAlreadySeen"
	SkinStarterTip                Name = "skinStarterTip"
	LimitedEdition                Name = "limitedEdition"
	ForceLite                     Name = "forceLite"
	StartOfDayHour                Name = "startOfDayHour"
	EventSchedule                 Name = "eventSchedule"
	AutomaticDatabaseBackupPeriod Name = "automaticDatabaseBackupPeriod"
	DatabaseBackupLast            Name = "databaseBackupLast"
	DatabaseBackupLocation        Name = "databaseBackupLocation"
	WatchFolders                  Name = "watchFolders"
	FluidAnalysis                 Name = "fluidAnalysis"
	FluidRange                    Name = "fluidRange"
	FluidSensitivity              Name = "fluidSensitivity"
	FluidDownbeatSensitivity      Name = "fluidDownbeatSensitivity"
	Guid2                         Name = "guid2"
	ActionEditorDefaultView       Name = "actionEditorDefaultView"
	AiPromptQuality               Name = "aiPromptQuality"
	// performance
	StemsRealtimeSeparation   Name = "stemsRealtimeSeparation"
	StemsSavedStems           Name = "stemsSavedStems"
	StemsFix                  Name = "stemsFix"
	StemsSavedFolder          Name = "stemsSavedFolder"
	StemsFixExtra             Name = "stemsFixExtra"
	StemsSpeed                Name = "stemsSpeed"
	SkinUseLowPowerGPU        Name = "skinUseLowPowerGPU"
	SkinFPS                   Name = "skinFPS"
	SampleRate                Name = "sampleRate"
	Latency                   Name = "latency"
	MaxPreloadLength          Name = "maxPreloadLength"
	MaxStemLength             Name = "maxStemLength"
	PitchQuality              Name = "pitchQuality"
	ScratchFilterQuality      Name = "scratchFilterQuality"
	SongLoadPriority          Name = "songLoadPriority"
	ExperimentalBeatAnalyzer  Name = "experimentalBeatAnalyzer"
	ExperimentalSkinEngine    Name = "experimentalSkinEngine"
	UseOpengl                 Name = "useOpengl"
	ExperimentalWaveColors    Name = "experimentalWaveColors"
	AnalyzeSongsOnView        Name = "analyzeSongsOnView"
	KeepBPMonAnalyzerUpdate   Name = "keepBPMonAnalyzerUpdate"
	PeakAudioCpu              Name = "peakAudioCpu"
	PeakAudioCpuStems         Name = "peakAudioCpuStems"
	ExperimentalFasterStartup Name = "experimentalFasterStartup"
)

// Categories maps each known option to its settings.xml category.
var Categories = map[Name]string{
	AutoBPMMatch:                      "automation",
	AutoPitchLock:                     "automation",
	AutoGain:                          "automation",
	AutoKey:                           "automation",
	AutoCue:                           "automation",
	SmartPlay:                         "automation",
	SmartPlayLimitPitchRange:          "automation",
	SmartCue:                          "automation",
	SmartLoop:                         "automation",
	AutoBpmStabilizer:                 "automation",
	AutoBpmStabilizerKeepBpmOnExit:    "automation",
	AutoBpmStabilizerMaxRange:         "automation",
	QuantizeLoop:                      "automation",
	QuantizeSetCue:                    "automation",
	QuantizeScratch:                   "automation",
	GlobalQuantize:                    "automation",
	SmartScratch:                      "automation",
	CueLoopAutoSync:                   "automation",
	ResetPitchOnLoad:                  "automation",
	ResetEqOnLoad:                     "automation",
	ResetStemsOnLoad:                  "automation",
	ResetFXOnLoad:                     "automation",
	ResetKeyOnLoad:                    "automation",
	ResetGainOnLoad:                   "automation",
	AutoHeadphones:                    "automation",
	PflOnSelect:                       "automation",
	KeyMatching:                       "automation",
	PlayMode:                          "controls",
	CueMode:                           "controls",
	HotcueMode:                        "controls",
	UpdateHotCueOnCueCombo:            "controls",
	HotcueSavesLoop:                   "controls",
	LoopBackMode:                      "controls",
	LoopAutoMove:                      "controls",
	LoopDefault:                       "controls",
	LoopRollDefault:                   "controls",
	Beatjump:                          "controls",
	KeepPlayingPastEnd:                "controls",
	KeepPlayStatusOnLoadSong:          "controls",
	EqMode:                            "controls",
	DefaultStemsEqMode:                "controls",
	EqModeDual:                        "controls",
	StemsBleedMuteVocal:               "controls",
	StemsBleedMuteInstru:              "controls",
	StemsBleedOnlyVocal:               "controls",
	StemsBleedOnlyInstru:              "controls",
	StemsSplitLeftRight:               "controls",
	VinylMode:                         "controls",
	MasterTempo:                       "controls",
	PitchRange:                        "controls",
	AutoPitchRange:                    "controls",
	PitchResetSpeed:                   "controls",
	FaderStart:                        "controls",
	FaderStartStop:                    "controls",
	CrossfaderCurve:                   "controls",
	CrossfaderDisable:                 "controls",
	CrossfaderCustom:                  "controls",
	CrossfaderHamster:                 "controls",
	LevelfaderHamster:                 "controls",
	Effects:                           "controls",
	FxLists:                           "controls",
	FxListsCurrent:                    "controls",
	FxShowLegacyIgnore:                "controls",
	InternalPluginLocations:           "controls",
	MasterEffects:                     "controls",
	MixFx:                             "controls",
	PluginBanks:                       "controls",
	PadsPagesOrder:                    "controls",
	PadsPagesHidden:                   "controls",
	SixteenPadsMode:                   "controls",
	PadsPagesChanged:                  "controls",
	PadsSkinIndependent:               "controls",
	LoopPadPage:                       "controls",
	AutoSortCues:                      "controls",
	AutoBpmTransitionLength:           "controls",
	SkinWaveformType:                  "skins",
	SkinOverviewType:                  "skins",
	SkinWaveformScratchType:           "skins",
	ColoredWaveforms:                  "skins",
	WaveUseFrequency:                  "skins",
	WaveGrayOnKill:                    "skins",
	ShowLyrics:                        "skins",
	LyricsWaveformSize:                "skins",
	GetLyrics:                         "skins",
	WaveformCenter:                    "skins",
	SkinPlayheadShadow:                "skins",
	ShowGridLines:                     "skins",
	ShowBpmChangesAbove:               "skins",
	BeatCounterRange:                  "skins",
	RhythmZoom:                        "skins",
	ScratchZoomVertical:               "skins",
	RhythmZoomSaved:                   "skins",
	ScratchZoomSaved:                  "skins",
	TouchScreenMode:                   "skins",
	MultiTouchTwoFingerScroll:         "skins",
	OnScreenKeyboard:                  "skins",
	KeyboardShowKeymapOverlay:         "skins",
	KeyboardKeymapOverlayOnStickyKeys: "skins",
	SkinEmptyButtons:                  "skins",
	CustomButtons:                     "skins",
	Skin3FxLayout:                     "skins",
	Skin6FxLayout:                     "skins",
	VuMeter:                           "skins",
	ClockDisplay:                      "skins",
	DateFormat:                        "skins",
	CueDisplay:                        "skins",
	SavedLoopDisplay:                  "skins",
	DisplayTime:                       "skins",
	KeyDisplay:                        "skins",
	CpuMeter:                          "skins",
	HideSongInfo:                      "skins",
	Tooltip:                           "skins",
	TooltipDelay:                      "skins",
	ShowCoverForDragDrop:              "skins",
	RPM:                               "skins",
	DialogsColorTheme:                 "skins",
	Cleartype:                         "skins",
	Maximized:                         "skins",
	Skin:                              "skins",
	SkinPosition:                      "skins",
	SkinWindows:                       "skins",
	SkinPanels:                        "skins",
	SkinTextzones:                     "skins",
	SkinSplitState:                    "skins",
	SkinRacks:                         "skins",
	ColoredWaveformsDynamicStems:      "skins",
	AudioAutoDetect:                   "audio",
	ExclusiveAudioAccess:              "audio",
	SplitHeadphones:                   "audio",
	EqualizerInHeadphones:             "audio",
	HeadphonesGain:                    "audio",
	PrelistenOutput:                   "audio",
	BoothMicrophone:                   "audio",
	MicrophoneToMaster:                "audio",
	MetronomeVolume:                   "audio",
	GainSliderIncludesAutoGain:        "audio",
	FaderCurve:                        "audio",
	ZeroDB:                            "audio",
	RampStartTime:                     "audio",
	RampStopTime:                      "audio",
	RampScratchTime:                   "audio",
	EqualizerFrequencySpread:          "audio",
	EqualizerLowFrequency:             "audio",
	EqualizerMidFrequency:             "audio",
	EqualizerHighFrequency:            "audio",
	FilterDefaultResonance:            "audio",
	FxProcessing:                      "audio",
	UseVideoSkin:                      "video",
	VideoSkin:                         "video",
	ShowVideoSkinOnPreview:            "video",
	VideoLogo:                         "video",
	VideoLogoImage:                    "video",
	VideoLogoSize:                     "video",
	VideoLogoPosition:                 "video",
	VideoCrossfader:                   "video",
	VideoVolumeLink:                   "video",
	VideoTransition:                   "video",
	VideoTransitionList:               "video",
	VideoRandomTransition:             "video",
	VideoFx:                           "video",
	VideoAudioOnlyVisualisation:       "video",
	LetterBoxing:                      "video",
	VideoFPS:                          "video",
	VideoMicroFrames:                  "video",
	VideoResampleQuality:              "video",
	VideoShaderQuality:                "video",
	VideoUseDXVA:                      "video",
	VideoDriver:                       "video",
	VideoMaxMemory:                    "video",
	VideoDelay:                        "video",
	VideoWindowAlwaysOnTop:            "video",
	VideoWindowPosition:               "video",
	VideoCreateLinkOnDrop:             "video",
	StartVideoOnLoad:                  "video",
	LyricsCensoredWords:               "video",
	LyricsCensorMatching:              "video",
	LyricsCensorVideo:                 "video",
	LyricsCensorAudio:                 "video",
	KaraokeBackground:                 "karaoke",
	KaraokeBackgroundMusic:            "karaoke",
	KaraokeBackgroundImage:            "karaoke",
	KaraokeBackgroundVolume:           "karaoke",
	KaraokeVideoSkin:                  "karaoke",
	KaraokeSkipSilence:                "karaoke",
	KaraokeAutoRemovePlayed:           "karaoke",
	KaraokeDualDeck:                   "karaoke",
	MixerOrder:                        "controllers",
	ControllerTakeoverMode:            "controllers",
	ControllerTakeoverModePitch:       "controllers",
	TouchWheelBackspin:                "controllers",
	TouchWheelForwardspin:             "controllers",
	TouchWheelSpinThreshold:           "controllers",
	JogSensitivityScratch:             "controllers",
	JogSensitivityCue:                 "controllers",
	JogSensitivityBend:                "controllers",
	JogVibrationProtection:            "controllers",
	MotorWheelInstantPlay:             "controllers",
	MotorWheelInstantStop:             "controllers",
	MotorWheelSmoothPercent:           "controllers",
	MotorWheelLockTime:                "controllers",
	ControllerRefreshRate:             "controllers",
	ControllerWaveFormZoom:            "controllers",
	DisableBuiltInDefinitions:         "controllers",
	CreateMidiLog:                     "controllers",
	MidiLogLevel:                      "controllers",
	ShowControllersSubDevices:         "controllers",
	ControllersCustomization:          "controllers",
	DjcButtons:                        "controllers",
	ControllerState:                   "controllers",
	ControllerMenu:                    "controllers",
	TimecodeMode:                      "timecode",
	TimecodeType:                      "timecode",
	TimecodeLeadInTime:                "timecode",
	TimecodeAntiSkip:                  "timecode",
	TimecodeNeedleDropSync:            "timecode",
	TimecodePitchSliderIgnoreBend:     "timecode",
	TimecodeSilence:                   "timecode",
	TimecodeCalibrationVolume:         "timecode",
	TimecodeCalibrationPhase:          "timecode",
	SamplerBank:                       "sampler",
	SamplerTriggerMode:                "sampler",
	SamplerDefaultLoopMode:            "sampler",
	SamplerForceNbColumns:             "sampler",
	SamplerSpanAcrossDecks:            "sampler",
	SamplerExportLossless:             "sampler",
	SamplerDontSaveSource:             "sampler",
	SamplerRootFolder:                 "sampler",
	SamplerHideDefaultBanks:           "sampler",
	SamplerHideLegacyBanks:            "sampler",
	SamplerOutputDeck:                 "sampler",
	SamplerApplyEffectsOnDeckOutput:   "sampler",
	SamplerVideoVolumeLink:            "sampler",
	AutoSideview:                      "sampler",
	SamplerImageSize:                  "sampler",
	SamplerHeadphones:                 "sampler",
	SamplerShowEffects:                "sampler",
	SamplerShowWaveform:               "sampler",
	SamplerIndependentDeckBanks:       "sampler",
	SamplerRecordStemsPads:            "sampler",
	SamplerRecordLength:               "sampler",
	ShoutoutStyle:                     "sampler",
	ShoutoutVoice:                     "sampler",
	ShoutoutOver:                      "sampler",
	FileFormats:                       "browser",
	RootFoldersLocation:               "browser",
	BrowserShortcuts:                  "browser",
	BrowserShortcutsIcons:             "browser",
	BrowserShortcutsCustomIconFile:    "browser",
	BrowserShortcutsDefaultIcon:       "browser",
	ITunesDatabaseFile:                "browser",
	SeratoFolder:                      "browser",
	TraktorFolder:                     "browser",
	RekordboxFolder:                   "browser",
	ImportV7Databases:                 "browser",
	IgnoreDrives:                      "browser",
	ReadOnly:                          "browser",
	SearchInFolder:                    "browser",
	SearchInDB:                        "browser",
	SearchInContentUnlimited:          "browser",
	SearchInOnlineCatalogs:            "browser",
	FolderSearch:                      "browser",
	FolderSearchOptions:               "browser",
	FolderSearchAdditionalListFolders: "browser",
	ContentUnlimitedWhenEmpty:         "browser",
	OnlineCatalogsWhenEmpty:           "browser",
	ContentUnlimitedCatalogs:          "browser",
	OnlineCatalogs:                    "browser",
	OnlineCatalogsContentPreference:   "browser",
	ShowMusic:                         "browser",
	ShowVideo:                         "browser",
	ShowKaraoke:                       "browser",
	SearchFields:                      "browser",
	BrowserColumns:                    "browser",
	BrowserSort:                       "browser",
	BrowserGridColumns:                "browser",
	InfoviewColumns:                   "browser",
	ShowHorizontalSideList:            "browser",
	LockFolderOrder:                   "browser",
	KeepSortOrder:                     "browser",
	RememberRecurse:                   "browser",
	BrowserSearchByFirstLetter:        "browser",
	LastSelectedFolder:                "browser",
	CoverFlow:                         "browser",
	LastTrackListDate:                 "browser",
	HistoryDelay:                      "browser",
	WriteHistory:                      "browser",
	PrelistenVisible:                  "browser",
	PrelistenStopOnChange:             "browser",
	PrelistenStartPos:                 "browser",
	AutoSearchDB:                      "browser",
	ShowZipKaraoke:                    "browser",
	ShowM3UAsFolders:                  "browser",
	FontSize:                          "browser",
	BrowserPadding:                    "browser",
	BrowserBPMDigits:                  "browser",
	SavePlaylist:                      "browser",
	SaveUnplayedToSidelist:            "browser",
	RemovePlayedFromSidelist:          "browser",
	BrowserTextFit:                    "browser",
	TracklistFormat:                   "browser",
	ShellIcons:                        "browser",
	SideviewShortcuts:                 "browser",
	SideViewShortcutsHidden:           "browser",
	SideView:                          "browser",
	GridView:                          "browser",
	TriggerPadView:                    "browser",
	SideViewReco:                      "browser",
	RemixesViewProvider:               "browser",
	LiveFeedbackProviders:             "browser",
	LogUnsuccessfulSearches:           "browser",
	Shazam:                            "browser",
	ChartsCountry:                     "browser",
	FilterFolderSplitGenreBySlash:     "browser",
	BrowserAutoZoom:                   "browser",
	BrowserFontSizeButtons:            "browser",
	BrowserPreviousFoldersButton:      "browser",
	BrowserDaysSongsAreNew:            "browser",
	BrowserShowSideviewInLists:        "browser",
	DisableHotplugForNewLists:         "browser",
	DisableDuplicateForNewLists:       "browser",
	BrowserAutoExportM3U:              "browser",
	BrowserShowLegacyM3UPlaylists:     "browser",
	BrowserAutoOpenNewDrive:           "browser",
	CdjExportStemsConfig:              "browser",
	CdjExportStems:                    "browser",
	CdjExportCompatibility:            "browser",
	CdjExportShowAllDrives:            "browser",
	CdjExportAutoSyncCues:             "browser",
	CdjExportCuesAsMemoryPoints:       "browser",
	QuickFilters:                      "browser",
	ColorRules:                        "browser",
	User1FieldName:                    "browser",
	User2FieldName:                    "browser",
	FavoriteGenres:                    "browser",
	FavoriteTags1:                     "browser",
	FavoriteTags2:                     "browser",
	GridViewMaxColumns:                "browser",
	GetTagsAuto:                       "tags",
	SetTagsAuto:                       "tags",
	CoverDownload:                     "tags",
	GetTitleFromTags:                  "tags",
	GetRatingFromTags:                 "tags",
	GetCommentFromTags:                "tags",
	GetCuesFromTags:                   "tags",
	GetTagFromZip:                     "tags",
	GetRemixWhenParsingFilenames:      "tags",
	UseKeyFromTag:                     "tags",
	CleanTagsInDeckDisplay:            "tags",
	FolderTreeDoubleClick:             "tags",
	AutomixMode:                       "automix",
	FadeLength:                        "automix",
	AutomixRepeat:                     "automix",
	AutomixAutoRemovePlayed:           "automix",
	AutomixDualDeck:                   "automix",
	AutoMixBeatMatchOnFade:            "automix",
	AutomixSkipLength:                 "automix",
	AutomixMaxLength:                  "automix",
	AutomixDoubleClick:                "automix",
	AutomixTempoMode:                  "automix",
	InternetProxyURL:                  "internet",
	InternetProxyPort:                 "internet",
	InternetProxyUsername:             "internet",
	InternetProxyPassword:             "internet",
	InternetLogin:                     "internet",
	StayLoggedIn:                      "internet",
	DontLogin:                         "internet",
	OneTimeMsg:                        "internet",
	CheckUpdates:                      "internet",
	EarlyAccessUpdates:                "internet",
	SendHistory:                       "internet",
	SendAnonymousStats:                "internet",
	AutoRefreshDRM:                    "internet",
	LiveFeedback:                      "internet",
	LiveFeedbackUseBpm:                "internet",
	UsageStats:                        "internet",
	NetsearchVideoQuality:             "internet",
	NetsearchAudioQuality:             "internet",
	XiamiLogin:                        "internet",
	DeezerAccessCode:                  "internet",
	DeezerLoginStatus:                 "internet",
	SoundcloudRefreshCode:             "internet",
	SoundcloudAccessCode2:             "internet",
	TidalRefreshCode:                  "internet",
	TidalAccessCode2:                  "internet",
	GdriveRefreshCode:                 "internet",
	DropboxRefreshCode:                "internet",
	OnedriveRefreshCode:               "internet",
	IcloudRefreshCode:                 "internet",
	CloudDriveEngine:                  "internet",
	CloudDriveSynchronization:         "internet",
	CloudDriveFullAccess:              "internet",
	CloudDriveSync:                    "internet",
	CloudDrivePauseSync:               "internet",
	IRemote:                           "internet",
	IRemoteList:                       "internet",
	IRemoteDefaultPort:                "internet",
	VdjRemoteDevices:                  "internet",
	VdjRemoteIPs:                      "internet",
	Os2l:                              "internet",
	Os2lDirectIp:                      "internet",
	Os2lBeatOffset:                    "internet",
	OscPort:                           "internet",
	OscPortBack:                       "internet",
	OscInitSubscribe:                  "internet",
	AskTheDJMonitoring:                "internet",
	AskTheDJFrequency:                 "internet",
	SpotifyAudioQuality:               "internet",
	SpotifySharedPlaylists:            "internet",
	Sprftk:                            "internet",
	RecordFile:                        "record",
	RecordFormat:                      "record",
	RecordQuality:                     "record",
	RecordAutoStart:                   "record",
	RecordWaitForSound:                "record",
	RecordPauseOnSilence:              "record",
	RecordOverwrite:                   "record",
	RecordAutoSplit:                   "record",
	RecordWriteCueFile:                "record",
	RecordVideoResolution:             "record",
	RecordVideoHardwareAcceleration:   "record",
	RecordMicrophone:                  "record",
	RecordBitDepth:                    "record",
	RecordVideoFps:                    "record",
	RecordVideoCodec:                  "record",
	BroadcastMode:                     "broadcast",
	BroadcastVideoQuality:             "broadcast",
	BroadcastVideoQualityCustom:       "broadcast",
	BroadcastServer:                   "broadcast",
	BroadcastDirectFormat:             "broadcast",
	BroadcastDirectPort:               "broadcast",
	BroadcastDirectQuality:            "broadcast",
	BroadcastDirectMaxClients:         "broadcast",
	BroadcastDirectName:               "broadcast",
	BroadcastSongInfo:                 "broadcast",
	BroadcastSongInfoFormat:           "broadcast",
	PodcastName:                       "broadcast",
	BroadcastVideoProvider:            "broadcast",
	BroadcastVideoURL:                 "broadcast",
	BroadcastVideoKey:                 "broadcast",
	Language:                          "options",
	LoadSecurity:                      "options",
	EndOfSongWarning:                  "options",
	AutoDiscMarker:                    "options",
	SandboxSplitHeadphones:            "options",
	SandboxPreviewOnly:                "options",
	VDJScriptGlobalVariables:          "options",
	CrashGuard:                        "options",
	CrashReportLevel:                  "options",
	PoiEditorShowAll:                  "options",
	PoiEditorSnap:                     "options",
	Database:                          "options",
	LastUsedBuild:                     "options",
	LastUse:                           "options",
	Timestamp:                         "options",
	Guid:                              "options",
	NonColoredPoi:                     "options",
	ColorPicker:                       "options",
	ColorPickersystemCustom:           "options",
	LightShowProgram:                  "options",
	SettingPage:                       "options",
	ShowTutorials:                     "options",
	ShopDemoMode:                      "options",
	DontShowAgain:                     "options",
	AutoUpdateFailedCount:             "options",
	AutoUpdateFailedSvn:               "options",
	AutoUpdateFailedTime:              "options",
	VstFxFolder:                       "options",
	ShowTipOfTheDay:                   "options",
	TipOfTheDayAlreadySeen:            "options",
	SkinStarterTip:                    "options",
	LimitedEdition:                    "options",
	ForceLite:                         "options",
	StartOfDayHour:                    "options",
	EventSchedule:                     "options",
	AutomaticDatabaseBackupPeriod:     "options",
	DatabaseBackupLast:                "options",
	DatabaseBackupLocation:            "options",
	WatchFolders:                      "options",
	FluidAnalysis:                     "options",
	FluidRange:                        "options",
	FluidSensitivity:                  "options",
	FluidDownbeatSensitivity:          "options",
	Guid2:                             "options",
	ActionEditorDefaultView:           "options",
	AiPromptQuality:                   "options",
	StemsRealtimeSeparation:           "performance",
	StemsSavedStems:                   "performance",
	StemsFix:                          "performance",
	StemsSavedFolder:                  "performance",
	StemsFixExtra:                     "performance",
	StemsSpeed:                        "performance",
	SkinUseLowPowerGPU:                "performance",
	SkinFPS:                           "performance",
	SampleRate:                        "performance",
	Latency:                           "performance",
	MaxPreloadLength:                  "performance",
	MaxStemLength:                     "performance",
	PitchQuality:                      "performance",
	ScratchFilterQuality:              "performance",
	SongLoadPriority:                  "performance",
	ExperimentalBeatAnalyzer:          "performance",
	ExperimentalSkinEngine:            "performance",
	UseOpengl:                         "performance",
	ExperimentalWaveColors:            "performance",
	AnalyzeSongsOnView:                "performance",
	KeepBPMonAnalyzerUpdate:           "performance",
	PeakAudioCpu:                      "performance",
	PeakAudioCpuStems:                 "performance",
	ExperimentalFasterStartup:         "performance",
}
