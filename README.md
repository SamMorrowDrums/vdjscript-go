# VDJScript for Go

An independent, standard-library-only Go package for building VirtualDJ
commands and sending them through the
[Network Control plugin](https://www.virtualdj.com/wiki/NetworkControlPlugin).

```sh
go get github.com/SamMorrowDrums/vdjscript-go
```

Network Control requires VirtualDJ 2023 or newer, a VirtualDJ Pro license,
and an installed and enabled plugin. Use the address and port configured
for your instance. Prefer loopback; HTTP does not encrypt bearer tokens.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/SamMorrowDrums/vdjscript-go"
)

func main() {
	client, err := vdjscript.NewNetworkControl(
		"http://127.0.0.1:8080", os.Getenv("VDJ_NETWORK_CONTROL_TOKEN"),
	)
	if err != nil {
		log.Fatal(err)
	}
	catalogue, err := vdjscript.Default()
	if err != nil {
		log.Fatal(err)
	}
	script, err := catalogue.DeckCommand(1, "get_bpm")
	if err != nil {
		log.Fatal(err)
	}
	bpm, err := client.Query(context.Background(), script)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(bpm)
}
```

`Query` returns text. `Execute` sends an action without retrying and returns
the plugin's boolean result; it does not verify the resulting state. Both
surface VDJScript error replies as `ErrScript`, even on HTTP 200. Only run
trusted scripts: a deck selector does not make a global command deck-local.

`Setting` reads a VirtualDJ option. `SetSetting` writes an option and
verifies the caller-supplied expected readback because the plugin may
acknowledge a write without changing the value. Settings can be global;
change them only when it is safe to do so. Offline configuration editing
and options not exposed by the plugin are not supported.

The bundled catalogue contains 925 canonical verbs and their aliases,
organized by section. Its identifiers come from the published
[VDJScript reference](https://www.virtualdj.com/manuals/virtualdj/appendix/vdjscriptverbs.html);
it does not reproduce the manual's descriptions. `Lookup` resolves names and
aliases, `Verbs` enumerates the inventory, and `Token` and `Text` build single
arguments. Catalogue inclusion is not a guarantee of argument semantics,
plugin support, or safe operation on a given installation.

The Go library is [MIT licensed](LICENSE). VirtualDJ and its plugin are
separate products and are not included. This project is not affiliated with
or endorsed by Atomix Productions.
