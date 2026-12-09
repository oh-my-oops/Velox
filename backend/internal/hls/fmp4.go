package hls

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
)

// FirstDecodeTime returns, in seconds, the decode time of the first sample in an
// fMP4 media segment: the segment's tfdt divided by the timescale in the init
// segment's mdhd. Both files must hold a single track.
func FirstDecodeTime(initPath, segPath string) (float64, error) {
	initData, err := os.ReadFile(initPath)
	if err != nil {
		return 0, err
	}
	segData, err := os.ReadFile(segPath)
	if err != nil {
		return 0, err
	}

	mdhd, err := findBox(initData, "moov", "trak", "mdia", "mdhd")
	if err != nil {
		return 0, fmt.Errorf("init segment: %w", err)
	}
	// mdhd: version(1) flags(3), then created/modified (4 or 8 bytes each), then timescale(4).
	timescaleAt := 12
	if len(mdhd) > 0 && mdhd[0] == 1 {
		timescaleAt = 20
	}
	if len(mdhd) < timescaleAt+4 {
		return 0, errors.New("init segment: short mdhd")
	}
	timescale := binary.BigEndian.Uint32(mdhd[timescaleAt:])
	if timescale == 0 {
		return 0, errors.New("init segment: zero timescale")
	}

	tfdt, err := findBox(segData, "moof", "traf", "tfdt")
	if err != nil {
		return 0, fmt.Errorf("media segment: %w", err)
	}
	var decodeTime uint64
	switch {
	case len(tfdt) >= 12 && tfdt[0] == 1:
		decodeTime = binary.BigEndian.Uint64(tfdt[4:])
	case len(tfdt) >= 8 && tfdt[0] == 0:
		decodeTime = uint64(binary.BigEndian.Uint32(tfdt[4:]))
	default:
		return 0, errors.New("media segment: bad tfdt")
	}
	// With B-frames the first sample is shown after it is decoded: add its
	// composition offset from the trun box, when there is one. The muxer then
	// shifts the whole track back by an edit list with a single entry, which
	// ExoPlayer and ffmpeg both apply.
	var offset int64
	if trun, err := findBox(segData, "moof", "traf", "trun"); err == nil {
		offset = firstCompositionOffset(trun)
	}
	if elst, err := findBox(initData, "moov", "trak", "edts", "elst"); err == nil {
		offset -= singleEditMediaTime(elst)
	}
	return (float64(decodeTime) + float64(offset)) / float64(timescale), nil
}

// singleEditMediaTime returns the media time (in the track's timescale) that an
// edit list made of one edit spanning the whole track starts at, or 0 for any
// other edit list.
func singleEditMediaTime(elst []byte) int64 {
	if len(elst) < 8 || binary.BigEndian.Uint32(elst[4:]) != 1 {
		return 0
	}
	var duration uint64
	var mediaTime int64
	if elst[0] == 1 {
		if len(elst) < 24 {
			return 0
		}
		duration = binary.BigEndian.Uint64(elst[8:])
		mediaTime = int64(binary.BigEndian.Uint64(elst[16:]))
	} else {
		if len(elst) < 16 {
			return 0
		}
		duration = uint64(binary.BigEndian.Uint32(elst[8:]))
		mediaTime = int64(int32(binary.BigEndian.Uint32(elst[12:])))
	}
	if duration != 0 || mediaTime < 0 {
		return 0
	}
	return mediaTime
}

// firstCompositionOffset reads the first sample's composition time offset from a
// trun payload, or 0 when the box doesn't carry one.
func firstCompositionOffset(trun []byte) int64 {
	if len(trun) < 8 {
		return 0
	}
	version := trun[0]
	flags := uint32(trun[1])<<16 | uint32(trun[2])<<8 | uint32(trun[3])
	if flags&0x800 == 0 || binary.BigEndian.Uint32(trun[4:]) == 0 {
		return 0
	}
	at := 8
	if flags&0x1 != 0 { // data offset
		at += 4
	}
	if flags&0x4 != 0 { // first sample flags
		at += 4
	}
	for _, f := range []uint32{0x100, 0x200, 0x400} { // duration, size, flags
		if flags&f != 0 {
			at += 4
		}
	}
	if len(trun) < at+4 {
		return 0
	}
	raw := binary.BigEndian.Uint32(trun[at:])
	if version == 1 {
		return int64(int32(raw))
	}
	return int64(raw)
}

// findBox follows path through nested ISO BMFF boxes and returns the payload of
// the last one (the bytes after its header).
func findBox(data []byte, path ...string) ([]byte, error) {
	for _, name := range path {
		payload, ok := childBox(data, name)
		if !ok {
			return nil, fmt.Errorf("no %s box", name)
		}
		data = payload
	}
	return data, nil
}

func childBox(data []byte, name string) ([]byte, bool) {
	for len(data) >= 8 {
		size := uint64(binary.BigEndian.Uint32(data))
		header := uint64(8)
		switch size {
		case 1:
			if len(data) < 16 {
				return nil, false
			}
			size = binary.BigEndian.Uint64(data[8:])
			header = 16
		case 0:
			size = uint64(len(data))
		}
		if size < header || size > uint64(len(data)) {
			return nil, false
		}
		if string(data[4:8]) == name {
			return data[header:size], true
		}
		data = data[size:]
	}
	return nil, false
}
