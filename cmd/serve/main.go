// Command serve runs the plugin as a process of its own, on the descriptors core hands it.
package main

import (
	oskind "github.com/opencharly/plugin-os"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(oskind.NewServer()) }
