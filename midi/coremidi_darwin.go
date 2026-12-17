//go:build darwin && cgo

package midi

/*
#cgo LDFLAGS: -framework CoreMIDI -framework CoreFoundation
#include <CoreMIDI/CoreMIDI.h>
#include <stdlib.h>
#include <stdint.h>

extern void vdjgoReceive(uintptr_t handle, Byte *data, int n);

static void readProc(const MIDIPacketList *pl, void *readRef, void *srcRef) {
	const MIDIPacket *p = &pl->packet[0];
	for (UInt32 i = 0; i < pl->numPackets; i++) {
		vdjgoReceive((uintptr_t)readRef, (Byte *)p->data, p->length);
		p = MIDIPacketNext(p);
	}
}

static CFStringRef cfstr(const char *s) {
	return CFStringCreateWithCString(NULL, s, kCFStringEncodingUTF8);
}

static int endpointName(MIDIEndpointRef e, CFStringRef prop, char *buf, int n) {
	CFStringRef s = NULL;
	if (MIDIObjectGetStringProperty(e, prop, &s) != 0 || s == NULL) return 0;
	Boolean ok = CFStringGetCString(s, buf, n, kCFStringEncodingUTF8);
	CFRelease(s);
	return ok;
}

// matches reports whether an endpoint's display name or name is want.
static int matches(MIDIEndpointRef e, const char *want) {
	char buf[512];
	if (endpointName(e, kMIDIPropertyDisplayName, buf, sizeof buf) && strcmp(buf, want) == 0) return 1;
	if (endpointName(e, kMIDIPropertyName, buf, sizeof buf) && strcmp(buf, want) == 0) return 1;
	return 0;
}

static MIDIEndpointRef findDestination(const char *want) {
	ItemCount n = MIDIGetNumberOfDestinations();
	for (ItemCount i = 0; i < n; i++) {
		MIDIEndpointRef e = MIDIGetDestination(i);
		if (matches(e, want)) return e;
	}
	return 0;
}

static MIDIEndpointRef findSource(const char *want) {
	ItemCount n = MIDIGetNumberOfSources();
	for (ItemCount i = 0; i < n; i++) {
		MIDIEndpointRef e = MIDIGetSource(i);
		if (matches(e, want)) return e;
	}
	return 0;
}

static int sourceName(int i, char *buf, int n) {
	return endpointName(MIDIGetSource(i), kMIDIPropertyDisplayName, buf, n);
}

static int destinationName(int i, char *buf, int n) {
	return endpointName(MIDIGetDestination(i), kMIDIPropertyDisplayName, buf, n);
}

typedef struct {
	MIDIClientRef client;
	MIDIPortRef out, in;
	MIDIEndpointRef dest;      // existing destination we send to, or 0
	MIDIEndpointRef vsrc, vdst; // our virtual endpoints, when there is no bus
} conn;

static OSStatus openConn(const char *name, MIDIEndpointRef dest, MIDIEndpointRef src, uintptr_t handle, conn *c) {
	CFStringRef n = cfstr(name);
	OSStatus s = MIDIClientCreate(n, NULL, NULL, &c->client);
	if (s) goto done;
	c->dest = dest;
	if (c->dest) {
		s = MIDIOutputPortCreate(c->client, n, &c->out);
		if (s) goto done;
		s = MIDIInputPortCreate(c->client, n, readProc, (void *)handle, &c->in);
		if (s) goto done;
		if (src) s = MIDIPortConnectSource(c->in, src, NULL);
	} else {
		s = MIDISourceCreate(c->client, n, &c->vsrc);
		if (s) goto done;
		s = MIDIDestinationCreate(c->client, n, readProc, (void *)handle, &c->vdst);
	}
done:
	CFRelease(n);
	return s;
}

static OSStatus sendConn(conn *c, const Byte *b, int n) {
	ByteCount size = n + 1024;
	MIDIPacketList *pl = malloc(size);
	if (!pl) return -1;
	MIDIPacket *p = MIDIPacketListInit(pl);
	p = MIDIPacketListAdd(pl, size, p, 0, n, b);
	OSStatus s = -1;
	if (p) s = c->dest ? MIDISend(c->out, c->dest, pl) : MIDIReceived(c->vsrc, pl);
	free(pl);
	return s;
}

static void closeConn(conn *c) {
	if (c->vsrc) MIDIEndpointDispose(c->vsrc);
	if (c->vdst) MIDIEndpointDispose(c->vdst);
	if (c->client) MIDIClientDispose(c->client);
}
*/
import "C"

import (
	"fmt"
	"runtime/cgo"
	"sync"
	"time"
	"unsafe"
)

type coreConn struct {
	mu     sync.Mutex
	c      C.conn
	handle cgo.Handle
	recv   func([]byte, time.Time)
	closed bool
}

//export vdjgoReceive
func vdjgoReceive(handle C.uintptr_t, data *C.Byte, n C.int) {
	at := time.Now()
	cc := cgo.Handle(handle).Value().(*coreConn)
	if cc.recv != nil && n > 0 {
		cc.recv(C.GoBytes(unsafe.Pointer(data), n), at)
	}
}

func openCore(name string, existing bool, recv func([]byte, time.Time)) (*coreConn, error) {
	cn := C.CString(name)
	defer C.free(unsafe.Pointer(cn))
	dest, src := C.findDestination(cn), C.findSource(cn)
	if existing && (src == 0 || dest == 0) {
		return nil, fmt.Errorf("%w: %q (source present: %t, destination present: %t)", ErrPortUnavailable, name, src != 0, dest != 0)
	}
	cc := &coreConn{recv: recv}
	cc.handle = cgo.NewHandle(cc)
	if s := C.openConn(cn, dest, src, C.uintptr_t(cc.handle), &cc.c); s != 0 {
		C.closeConn(&cc.c)
		cc.handle.Delete()
		return nil, fmt.Errorf("midi: open %q: CoreMIDI status %d", name, int(s))
	}
	return cc, nil
}

func (cc *coreConn) Write(msgs []byte) error {
	if len(msgs) == 0 {
		return nil
	}
	cc.mu.Lock()
	defer cc.mu.Unlock()
	if cc.closed {
		return ErrClosed
	}
	if s := C.sendConn(&cc.c, (*C.Byte)(unsafe.Pointer(&msgs[0])), C.int(len(msgs))); s != 0 {
		return fmt.Errorf("midi: send: CoreMIDI status %d", int(s))
	}
	return nil
}

func (cc *coreConn) Close() error {
	cc.mu.Lock()
	defer cc.mu.Unlock()
	if cc.closed {
		return nil
	}
	cc.closed = true
	C.closeConn(&cc.c)
	cc.handle.Delete()
	return nil
}

func listCore() (sources, destinations []string) {
	buf := (*C.char)(C.malloc(512))
	defer C.free(unsafe.Pointer(buf))
	for i := 0; i < int(C.MIDIGetNumberOfSources()); i++ {
		if C.sourceName(C.int(i), buf, 512) != 0 {
			sources = append(sources, C.GoString(buf))
		}
	}
	for i := 0; i < int(C.MIDIGetNumberOfDestinations()); i++ {
		if C.destinationName(C.int(i), buf, 512) != 0 {
			destinations = append(destinations, C.GoString(buf))
		}
	}
	return
}
