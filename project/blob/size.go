package blob

import (
	"errors"
	"os"
)

// Size is the plain size of a blob, worked out from its sealed size without opening it. A missing blob is an error
// that is os.ErrNotExist.
func (s *Store) Size(name string) (int64, error) {
	if err := checkName(name); err != nil {
		return 0, err
	}
	sealed, err := s.objs.size(name)
	if err != nil {
		return 0, err
	}
	return plainSize(sealed)
}

// plainSize undoes what Put adds: the magic and nonce prefix, then for each chunk a length and the GCM tag. Every
// chunk but the last is full, and the last holds less than a chunk, so the sealed size names one plain size.
func plainSize(sealed int64) (int64, error) {
	const head, per = int64(len(magic) + 8), int64(4 + 16)
	rest := sealed - head
	if rest < per {
		return 0, errors.New("not a sealed blob")
	}
	full := rest / (chunk + per)
	last := rest%(chunk+per) - per
	if last < 0 {
		return 0, errors.New("sealed blob is damaged")
	}
	return full*chunk + last, nil
}

func (d *disk) size(name string) (int64, error) {
	st, err := os.Stat(d.path(name))
	if err != nil {
		return 0, err
	}
	return st.Size(), nil
}
