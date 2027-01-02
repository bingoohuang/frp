//go:build !noweb

package fost

import (
	"embed"

	"github.com/fatedier/frp/assets"
)

//go:embed dist
var EmbedFS embed.FS

func init() {
	assets.Register(EmbedFS)
}
