package oskind

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesAnOperatingSystemAndNothingElse(t *testing.T) {
	const os = `"description":"d","family":"arch","package_manager":"pacman"`
	const init = `"init":{"container":"supervisord","system":"ns.systemd"}`
	plugintest.Schema(t, map[string]map[string]bool{
		"#Os": {
			`{` + os + `,` + init + `}`: true,
			`{` + os + `,` + init + `,"version":"44","base_user":"arch","inherit":["arch"],"inherit_package":["base"],"bootloader":"grub","workaround":"w"}`: true,
			`{` + os + `,` + init + `,"boot":{}}`:                                                                   true,
			`{` + os + `,` + init + `,"boot":{"firmware":"bios"}}`:                                                  true,
			`{` + os + `,` + init + `,"format":{"pacman":{"validate":["v"],"local_package":["p"]}}}`:                true,
			`{` + os + `,` + init + `,"bootstrap":{"install":"i","package":["base"],"cache_mount":["/var/cache"]}}`: true,
			`{` + os + `,` + init + `,"bootstrapper":{"pacstrap":"p"},"disk_layout":{"efi":"/boot","root":"/"}}`:    true,
			`{` + os + `,` + init + `,"installer":{"answer":"/a.ks","volume":"oemdrv"}}`:                            true,
			`{` + os + `}`: false,
			`{` + os + `,"init":{"container":"supervisord"}}`:                       false,
			`{` + os + `,"init":{"container":"supervisord","system":"s","vm":"s"}}`: false,
			`{` + os + `,"init":{"container":"Not A Name","system":"systemd"}}`:     false,
			`{` + init + `,"description":"d","family":"arch"}`:                      false,
			`{` + os + `,` + init + `,"boot":{"firmware":"coreboot"}}`:              false,
			`{` + os + `,` + init + `,"disk_layout":{"root":"relative"}}`:           false,
			`{` + os + `,` + init + `,"bootstrapper":{"dnf":"d"}}`:                  false,
			`{` + os + `,` + init + `,"packages":["base"]}`:                         false,
		},
	})
}
