package keystore

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// dpapi seals each secret with DPAPI for this Windows user and keeps it beside the state as name.dpapi: a copy of
// the folder opens on no other account or computer.
type dpapi struct{ dir string }

func osBackend(dir string) Backend { return dpapi{dir: dir} }

func (dpapi) Name() string { return "DPAPI" }

func (d dpapi) Get(name string) ([]byte, error) {
	sealed, err := os.ReadFile(filepath.Join(d.dir, name+".dpapi"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return crypt(sealed, false)
}

func (d dpapi) Put(name string, secret []byte) error {
	sealed, err := crypt(secret, true)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(d.dir, 0o700); err != nil {
		return err
	}
	tmp := filepath.Join(d.dir, name+".dpapi.tmp")
	if err := os.WriteFile(tmp, sealed, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(d.dir, name+".dpapi"))
}

// crypt seals or opens b with the user's DPAPI key, never showing a prompt.
func crypt(b []byte, seal bool) ([]byte, error) {
	if len(b) == 0 {
		return nil, errors.New("an empty secret")
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	var err error
	if seal {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _, _ = windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data))) }() //nolint:gosec // G103: DPAPI hands back memory the caller frees with LocalFree
	return append([]byte(nil), unsafe.Slice(out.Data, out.Size)...), nil                  //nolint:gosec // G103: the DPAPI output buffer, copied before it is freed
}
