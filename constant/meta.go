package constant

const (
	StaticComics          = "static-comics"
	StaticComicsEnvPrefix = "STATIC_COMICS"
)

var (
	Version      = "0.2.0"
	Distribution = "development"
	UserAgent    = ""
)

func init() {
	UserAgent = StaticComics + "/" + Version + " (+https://github.com/ryanmccool/static-comics)"
}
