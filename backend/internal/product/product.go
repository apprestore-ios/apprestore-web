package product

const (
	Name            = "apprestore"
	DisplayName     = "AppRestore"
	Tagline         = "Your apps, back on your iPhone"
	TaglineRu       = "Ваши приложения снова на iPhone"
	RepositoryUrl   = "https://github.com/apprestore-ios/apprestore-web"
	DefHttpPort     = "8080"
	DefManifestPort = "8443"
)

// Release builds override Version and Commit with -ldflags -X.
var (
	Version = "1.0.0"
	Commit  = ""
)

// ReleaseVersion returns "v<Version>" or "v<Version> (<Commit>)" when Commit is set.
func ReleaseVersion() string {
	if Commit == "" {
		return "v" + Version
	}
	return "v" + Version + " (" + Commit + ")"
}
