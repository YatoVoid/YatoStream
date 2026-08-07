package constants

import (
	"seanime/internal/util"
	"time"
)

const (
	Version              = "3.10.2"
	VersionName          = "Saisei"
	GcTime               = time.Minute * 30
	ConfigFileName       = "config.toml"
	MalClientId          = "51cb4294feb400f3ddc66a30f9b9a00f"
	DiscordApplicationId = "1224777421941899285"
	AnilistApiUrl        = "https://graphql.anilist.co"
)

const (
	SeanimeRoomsApiUrl   = "https://seanime.app/api/rooms"
	SeanimeRoomsApiWsUrl = "wss://seanime.app/api/rooms"
	SeanimeRoomsVersion  = "1.0.0"
)

// TODO(rebrand): points at a community marketplace (Bas1874/Seanime-Marketplace) instead of the
// official one, since the official marketplace stopped listing torrent and online streaming
// providers.
var DefaultExtensionMarketplaceURL = util.Decode("aHR0cHM6Ly9yYXcuZ2l0aHVidXNlcmNvbnRlbnQuY29tL0JhczE4NzQvU2VhbmltZS1NYXJrZXRwbGFjZS9tYWluL01hcmtldHBsYWNlL01haW4uanNvbg==")
var AnnouncementURL = util.Decode("aHR0cHM6Ly9yYXcuZ2l0aHVidXNlcmNvbnRlbnQuY29tLzVyYWhpbS9oaWJpa2UvcmVmcy9oZWFkcy9tYWluL3B1YmxpYy9hbm5vdW5jZW1lbnRzLmpzb24=")
var InternalMetadataURL = util.Decode("aHR0cHM6Ly9hbmltZS5jbGFwLmluZw==")
