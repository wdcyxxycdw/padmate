package ipc

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

// The private temporary directory also keeps the path below sun_path's
// 104-byte limit even for deeply nested application support directories.
type localListener struct {
	*net.UnixListener
	folder string
}

func (l *localListener) Close() error {
	return errors.Join(l.UnixListener.Close(), os.Remove(l.folder))
}
func (l *localListener) Accept() (net.Conn, error) {
	for {
		c, err := l.AcceptUnix()
		if err != nil {
			return nil, err
		}
		if clientProcessID(c) != 0 {
			return c, nil
		}
		_ = c.Close()
	}
}

func Listen(_ string, dir string) (*Endpoint, error) {
	dir, err := discoveryDir(dir)
	if err != nil {
		return nil, err
	}
	folder, err := os.MkdirTemp("/tmp", "padmate-")
	if err != nil {
		return nil, err
	}
	socket := filepath.Join(folder, "control.sock")
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: socket, Net: "unix"})
	if err != nil {
		_ = os.Remove(folder)
		return nil, err
	}
	listener := &localListener{l, folder}
	var token [32]byte
	if _, err = rand.Read(token[:]); err != nil {
		_ = listener.Close()
		return nil, err
	}
	d := Discovery{Pipe: socket, PID: uint32(os.Getpid()), Protocol: Protocol, Token: hex.EncodeToString(token[:])}
	if err = writeDiscovery(dir, d); err != nil {
		_ = listener.Close()
		return nil, err
	}
	return &Endpoint{Listener: listener, Dir: dir, Discovery: d}, nil
}
func Dial(ctx context.Context, dir string) (net.Conn, Discovery, error) {
	d, err := ReadDiscovery(dir)
	if err != nil {
		return nil, Discovery{}, err
	}
	if !validSocket(d.Pipe) {
		return nil, Discovery{}, errors.New("ipc: invalid socket name")
	}
	c, err := (&net.Dialer{}).DialContext(ctx, "unix", d.Pipe)
	if err != nil {
		return nil, Discovery{}, err
	}
	if clientProcessID(c) != d.PID {
		_ = c.Close()
		return nil, Discovery{}, errors.New("ipc: server identity mismatch")
	}
	return c, d, nil
}

func clientProcessID(c net.Conn) uint32 {
	sc, ok := c.(syscall.Conn)
	if !ok {
		return 0
	}
	raw, err := sc.SyscallConn()
	if err != nil {
		return 0
	}
	var pid uint32
	err = raw.Control(func(fd uintptr) {
		u, e := unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
		if e != nil || u.Uid != uint32(os.Geteuid()) {
			return
		}
		n, e := unix.GetsockoptInt(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERPID)
		if e == nil && n > 0 {
			pid = uint32(n)
		}
	})
	if err != nil {
		return 0
	}
	return pid
}
func writePrivate(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}
