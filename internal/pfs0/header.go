package pfs0

import (
	"encoding/binary"
	"fmt"
	"os"
)

type Header struct {
	Magic        string
	FileCount    uint32
	StrTableSize uint32
}

func ReadHeader(path string) (Header, error) {
	f, err := os.Open(path)
	if err != nil {
		return Header{}, err
	}
	defer f.Close()
	buf := make([]byte, 16)
	if _, err := f.Read(buf); err != nil {
		return Header{}, err
	}
	if string(buf[0:4]) != "PFS0" {
		return Header{}, fmt.Errorf("unexpected magic %q", string(buf[0:4]))
	}
	return Header{
		Magic:        "PFS0",
		FileCount:    binary.LittleEndian.Uint32(buf[4:8]),
		StrTableSize: binary.LittleEndian.Uint32(buf[8:12]),
	}, nil
}
