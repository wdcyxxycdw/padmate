package ownwindow

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>
#include <libproc.h>
#include <unistd.h>
static int foreground(void){
 @autoreleasepool { return NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier; }
}
static int ident(int pid,struct proc_bsdinfo* i){
 return proc_pidinfo(pid,PROC_PIDTBSDINFO,0,i,sizeof(*i))==sizeof(*i) && i->pbi_uid==geteuid();
}
*/
import "C"
import (
	"errors"
	"os"
	"path/filepath"
	"unsafe"
)

func ForegroundPID() uint32 { return uint32(C.foreground()) }
func Image(pid uint32) string {
	var buf [4096]C.char
	if pid == 0 || C.proc_pidpath(C.int(pid), unsafe.Pointer(&buf[0]), C.uint(len(buf))) <= 0 {
		return ""
	}
	return C.GoString(&buf[0])
}
func Matches(pid uint32, path string) bool { return path != "" && Image(pid) == path }
func Instance(pid uint32) (uint64, error) {
	var i C.struct_proc_bsdinfo
	if pid == 0 || C.ident(C.int(pid), &i) == 0 {
		return 0, errors.New("ownwindow: no such process for user")
	}
	return uint64(i.pbi_start_tvsec)*1000000 + uint64(i.pbi_start_tvusec), nil
}
func Alive(pid uint32, path string, created uint64) bool {
	t, err := Instance(pid)
	return err == nil && t == created && Matches(pid, path)
}
func Verify(ui, bridge uint32) (string, error) {
	var i C.struct_proc_bsdinfo
	if ui == 0 || bridge == 0 || C.ident(C.int(bridge), &i) == 0 || uint32(i.pbi_ppid) != ui {
		return "", errors.New("ownwindow: invalid bridge parent")
	}
	if _, err := Instance(ui); err != nil {
		return "", err
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(exe)
	if !Matches(bridge, filepath.Join(dir, "padmatectl")) {
		return "", errors.New("ownwindow: unexpected bridge")
	}
	path := Image(ui)
	root := filepath.Dir(filepath.Dir(dir))
	if filepath.Base(dir) == "ui-bin" && filepath.Base(filepath.Dir(dir)) == ".cache" {
		if path == filepath.Join(root, "app/node_modules/electron/dist/Electron.app/Contents/MacOS/Electron") {
			return path, nil
		}
	} else if filepath.Base(root) == "Contents" && path == filepath.Join(root, "MacOS", "Padmate") {
		return path, nil
	}
	return "", errors.New("ownwindow: unexpected UI")
}
