// Command vdjmidi sets up vdjscript-go's virtual MIDI controller for
// VirtualDJ.
//
//	vdjmidi list                  MIDI sources and destinations on this machine
//	vdjmidi files DIR [DRIVER]    write the definition and mapping under DIR
//	vdjmidi install [DRIVER]      write them into VirtualDJ's folder (restart VirtualDJ after)
//	vdjmidi watch [PORT]          print what VirtualDJ pushes back, with arrival times
//	vdjmidi restart-http [PORT]   cycle the Network Control master effect over MIDI
//
// PORT defaults to midi.DefaultPortName, macOS's IAC Driver bus "Bus 1"
// (Audio MIDI Setup > IAC Driver, "Device is online"). DRIVER defaults to
// midi.DefaultDriverName, "IAC Driver": VirtualDJ matches the device, not
// the port.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"sort"
	"time"

	vdjscript "github.com/SamMorrowDrums/vdjscript-go"
	"github.com/SamMorrowDrums/vdjscript-go/midi"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "vdjmidi:", err)
		os.Exit(1)
	}
}

func driver(args []string, i int) string {
	if len(args) > i {
		return args[i]
	}
	return midi.DefaultDriverName
}

func port(args []string, i int) string {
	if len(args) > i {
		return args[i]
	}
	return midi.DefaultPortName
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: vdjmidi list | files DIR [DRIVER] | install [DRIVER] | watch [PORT] | restart-http [PORT]")
	}
	switch args[0] {
	case "list":
		src, dst, err := midi.List()
		if err != nil {
			return err
		}
		for _, s := range src {
			fmt.Println("source     ", s)
		}
		for _, d := range dst {
			fmt.Println("destination", d)
		}
		return nil
	case "files":
		if len(args) < 2 {
			return fmt.Errorf("files needs a directory")
		}
		return midi.WriteFiles(args[1], driver(args, 2), midi.Layout())
	case "install":
		dir, err := midi.Install(driver(args, 1))
		if err != nil {
			return err
		}
		fmt.Printf("wrote %s and %s under %s; restart VirtualDJ to load them\n", midi.DefinitionFile, midi.MappingFile, dir)
		return nil
	case "restart-http":
		p, err := midi.OpenExisting(port(args, 1))
		if err != nil {
			return err
		}
		defer p.Close()
		return p.Send([]vdjscript.Action{midi.RestartNetworkControl})
	case "watch":
		p, err := midi.Open(port(args, 1))
		if err != nil {
			return err
		}
		defer p.Close()
		names := []string{}
		for _, c := range midi.Layout() {
			if c.Kind == midi.LED || c.Kind == midi.Bar {
				names = append(names, c.Name)
			}
		}
		sort.Strings(names)
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt)
		last := map[string]time.Time{}
		t := time.NewTicker(10 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return nil
			case <-t.C:
				for _, n := range names {
					if r, ok := p.Value(n); ok && r.At.After(last[n]) {
						last[n] = r.At
						fmt.Printf("%s %-22s %.3f\n", r.At.Format("15:04:05.000"), n, r.Value)
					}
				}
			}
		}
	}
	return fmt.Errorf("unknown command %q", args[0])
}
