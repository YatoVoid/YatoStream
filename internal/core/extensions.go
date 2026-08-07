package core

import (
	"os"
	"path/filepath"
	"seanime/internal/database/db_bridge"
	"seanime/internal/extension"
	"seanime/internal/extension_repo"
	"seanime/internal/library/anime"
	manga_providers "seanime/internal/manga/providers"

	"github.com/rs/zerolog"
)

func LoadCustomSourceExtensions(extensionRepository *extension_repo.Repository) {
	extensionRepository.LoadOnlyWrapper([]extension.Type{extension.TypeCustomSource}, func() {
		extensionRepository.ReloadExternalExtensions()
	})
}

func LoadExtensions(app *App, extensionRepository *extension_repo.Repository, logger *zerolog.Logger, config *Config) {
	// Load built-in extensions
	extensionRepository.ReloadBuiltInExtension(extension.Extension{
		ID:          manga_providers.LocalProvider,
		Name:        "Local",
		Version:     "",
		ManifestURI: "builtin",
		Language:    extension.LanguageGo,
		Type:        extension.TypeMangaProvider,
		Author:      "Seanime",
		Lang:        "multi",
		Icon:        "https://raw.githubusercontent.com/5rahim/hibike/main/icons/local-manga.png",
	}, manga_providers.NewLocal(config.Manga.LocalDir, logger))

	// Load external extensions
	//extensionRepository.ReloadExternalExtensions()
	extensionRepository.LoadOnlyWrapper([]extension.Type{extension.TypeMangaProvider, extension.TypeOnlinestreamProvider, extension.TypeAnimeTorrentProvider, extension.TypePlugin}, func() {
		extensionRepository.ReloadExternalExtensions()
	})

	installDefaultExtensionsOnce(extensionRepository, config, logger, "default-torrent-providers", defaultTorrentProviderManifests)
	installDefaultExtensionsOnce(extensionRepository, config, logger, "default-onlinestream-providers", defaultOnlinestreamProviderManifests)

	ensureDefaultTorrentAutoSelectProfile(app, logger)

	// settings may not exist yet at boot, HandleGettingStarted and HandleSaveSettings call this again once they do
	EnsureDefaultTorrentProviderSelected(app, extensionRepository, logger)
}

// TODO(rebrand): third party extensions, not affiliated with YatoStream. Picked from
// community listings for working status and clean security scans.
var defaultTorrentProviderManifests = []string{
	"https://raw.githubusercontent.com/faddix/seanime-animetosho-new/main/animetosho-new.json",
	"https://raw.githubusercontent.com/Bas1874/SubsPleaseSeanime/refs/heads/main/src/manifest.json",
	"https://raw.githubusercontent.com/Crashdaemon/Seanime-Torrentio/main/torrentio.json",
	"https://island.clap.ing/api/extensions/anime-torrent-providers/nyaa/nyaa.json",
}

var defaultOnlinestreamProviderManifests = []string{
	"https://raw.githubusercontent.com/kRYstall9/Seanime-streaming-providers/refs/heads/main/src/AnimeKai/manifest.json",
	"https://raw.githubusercontent.com/Thekingcrusher/online-stream-providers/refs/heads/main/hianime/manifest.json",
	"https://raw.githubusercontent.com/Thekingcrusher/online-stream-providers/refs/heads/main/kaa/manifest.json",
	"https://raw.githubusercontent.com/Pal-droid/Seanime-Providers/main/src/anime/animegg/manifest.json",
}

// preferred order for autoselect, an extension id not in this list still gets installed and stays
// pickable manually, it just doesn't take one of the 3 autoselect slots
var torrentAutoSelectOrder = []string{"animetosho-new", "SubsPlease-Provider", "torrentio"}

const defaultTorrentProviderPreferredID = "animetosho-new"

func installDefaultExtensionsOnce(extensionRepository *extension_repo.Repository, config *Config, logger *zerolog.Logger, markerName string, manifests []string) {
	markerPath := filepath.Join(config.Extensions.Dir, "."+markerName+"-installed")

	if _, err := os.Stat(markerPath); !os.IsNotExist(err) {
		return
	}

	installedAny := false
	for _, manifestURI := range manifests {
		if _, err := extensionRepository.InstallExternalExtension(manifestURI); err != nil {
			logger.Warn().Err(err).Str("manifestURI", manifestURI).Msg("extensions: Failed to auto-install default extension")
			continue
		}
		installedAny = true
	}
	if installedAny {
		_ = os.WriteFile(markerPath, []byte("ok"), 0644)
	}
}

// ensureDefaultTorrentAutoSelectProfile creates a profile that searches the top 3 torrent
// providers at once for torrent streaming and auto downloading, instead of just the single
// default provider. Only runs if no profile exists yet, never overwrites a user's own setup.
func ensureDefaultTorrentAutoSelectProfile(app *App, logger *zerolog.Logger) {
	if app == nil || app.Database == nil {
		return
	}

	if _, found := db_bridge.FindAutoSelectProfile(app.Database); found {
		return
	}

	if err := db_bridge.SaveAutoSelectProfile(app.Database, &anime.AutoSelectProfile{
		Providers: torrentAutoSelectOrder,
	}); err != nil {
		logger.Warn().Err(err).Msg("extensions: Failed to set default autoselect profile")
	}
}

// EnsureDefaultTorrentProviderSelected sets Library.TorrentProvider once a provider extension exists,
// but only if it was never set. An explicit "none" choice is a different value and stays untouched.
func EnsureDefaultTorrentProviderSelected(app *App, extensionRepository *extension_repo.Repository, logger *zerolog.Logger) {
	if app == nil || app.Database == nil {
		return
	}

	providers := extensionRepository.ListAnimeTorrentProviderExtensions()
	if len(providers) == 0 {
		return
	}

	settings, err := app.Database.GetSettings()
	if err != nil || settings == nil || settings.ID == 0 || settings.Library == nil {
		return
	}
	if settings.Library.TorrentProvider != "" {
		return
	}

	chosenID := providers[0].ID
	for _, p := range providers {
		if p.ID == defaultTorrentProviderPreferredID {
			chosenID = p.ID
			break
		}
	}

	settings.Library.TorrentProvider = chosenID
	if _, err := app.Database.UpsertSettings(settings); err != nil {
		logger.Warn().Err(err).Msg("extensions: Failed to set default torrent provider")
		return
	}

	app.InitOrRefreshModules()
}
