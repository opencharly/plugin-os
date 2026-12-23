package oskind

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/spec"
)

func TestTheRepositorySaysWhatThePluginDescribes(t *testing.T) {
	plugintest.Repository(t, plugintest.Start(t, "./cmd/serve", nil))
}

func TestAnOSResolvesToWhatItsAuthorWrote(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	body := spec.Opaque{"description": "d", "family": "arch", "package_manager": "pacman", "init": map[string]any{"container": "ns.supervisord", "system": "ns.systemd"}}
	got, failed := plugintest.Resolve(t.Context(), t, plugin, "os", spec.NodeInput{Identity: "arch", Body: body, Reference: map[string]spec.Resolved{}})
	if failed != "" || got.Value["family"] != "arch" || got.Digest == "" {
		t.Errorf("%+v, %q", got, failed)
	}
	delete(body, "init")
	if got, failed := plugintest.Resolve(t.Context(), t, plugin, "os", spec.NodeInput{Identity: "arch", Body: body, Reference: map[string]spec.Resolved{}}); failed == "" {
		t.Errorf("an os without its inits resolved to %+v", got)
	}
}
