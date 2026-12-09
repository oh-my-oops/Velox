package subtitle

import (
	"bytes"
	"errors"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// ErrUnknownEncoding is returned when the input is not UTF-8 and does not
// decode cleanly under any of the legacy encodings we try.
var ErrUnknownEncoding = errors.New("subtitle: unrecognized text encoding")

var (
	bomUTF8    = []byte{0xEF, 0xBB, 0xBF}
	bomUTF16LE = []byte{0xFF, 0xFE}
	bomUTF16BE = []byte{0xFE, 0xFF}
)

// legacyEncodings are tried in order when the input is not valid UTF-8.
//
// Windows-1258 comes first: it is the Vietnamese code page, and Vietnamese is
// the most common non-UTF-8 subtitle we see. Both code pages accept almost any
// byte, so "decodes without error" cannot separate them on its own — the
// scoring in decodeLegacy is what actually picks the winner.
var legacyEncodings = []struct {
	name string
	enc  encoding.Encoding
}{
	{"windows-1258", charmap.Windows1258},
	{"windows-1252", charmap.Windows1252},
}

// NormalizeToUTF8 converts subtitle bytes to BOM-less, NFC-normalised UTF-8.
//
// Uploaded subtitles routinely arrive as Windows-1258 (Vietnamese), Windows-1252
// or UTF-16, and rendering those bytes as if they were UTF-8 produces mojibake.
// Rather than store text we cannot read back, callers should treat
// ErrUnknownEncoding as a validation failure and tell the user to re-save the
// file as UTF-8.
//
// The result is NFC-normalised because Windows-1258 encodes Vietnamese tone
// marks as combining characters; without normalisation the same word can end up
// decomposed and render inconsistently across players.
func NormalizeToUTF8(data []byte) ([]byte, error) {
	if decoded, ok := decodeByBOM(data); ok {
		return norm.NFC.Bytes(decoded), nil
	}

	if utf8.Valid(data) {
		return norm.NFC.Bytes(data), nil
	}

	decoded, err := decodeLegacy(data)
	if err != nil {
		return nil, err
	}
	return norm.NFC.Bytes(decoded), nil
}

// decodeByBOM handles the byte-order marks we may encounter. UTF-16 without a
// BOM is not guessed: that would misread plenty of valid single-byte text.
func decodeByBOM(data []byte) ([]byte, bool) {
	switch {
	case bytes.HasPrefix(data, bomUTF8):
		return data[len(bomUTF8):], true

	case bytes.HasPrefix(data, bomUTF16LE):
		dec := unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM).NewDecoder()
		out, _, err := transform.Bytes(dec, data[len(bomUTF16LE):])
		return out, err == nil

	case bytes.HasPrefix(data, bomUTF16BE):
		dec := unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM).NewDecoder()
		out, _, err := transform.Bytes(dec, data[len(bomUTF16BE):])
		return out, err == nil
	}
	return nil, false
}

// decodeLegacy tries each legacy code page and keeps the best-scoring result.
func decodeLegacy(data []byte) ([]byte, error) {
	var best []byte
	bestScore := -1

	for _, candidate := range legacyEncodings {
		out, _, err := transform.Bytes(candidate.enc.NewDecoder(), data)
		if err != nil || !utf8.Valid(out) {
			continue
		}
		if score := scoreDecoded(out); score > bestScore {
			best, bestScore = out, score
		}
	}

	if best == nil {
		return nil, ErrUnknownEncoding
	}
	return best, nil
}

// scoreDecoded rates how much a decoded candidate looks like real subtitle
// prose. Latin letters and Vietnamese vowels score positively; control
// characters and replacement runes score negatively, which is what separates a
// correct code page from one that merely decoded without erroring.
func scoreDecoded(data []byte) int {
	score := 0
	for _, r := range string(data) {
		switch {
		case r == utf8.RuneError || (r < 0x20 && r != '\n' && r != '\r' && r != '\t'):
			score -= 5
		case r >= 0x0300 && r <= 0x036F: // combining diacritics: Vietnamese tone marks
			score += 2
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			score++
		case r >= 0x00C0 && r <= 0x1EF9: // Latin-1 supplement through Latin Extended Additional
			score += 2
		}
	}
	return score
}
