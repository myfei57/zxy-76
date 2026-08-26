package console

import "net/http"

func staticHandler(staticDir string) http.Handler {
	return http.FileServer(http.Dir(staticDir))
}
