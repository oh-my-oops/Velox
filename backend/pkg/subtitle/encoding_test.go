package subtitle

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/text/unicode/norm"
)

func TestNormalizeToUTF8_PassesThroughPlainUTF8(t *testing.T) {
	in := []byte("1\n00:00:01,000 --> 00:00:02,000\nXin chào thế giới\n")

	out, err := NormalizeToUTF8(in)
	if err != nil {
		t.Fatalf("NormalizeToUTF8() error = %v", err)
	}
	if string(out) != string(in) {
		t.Errorf("NormalizeToUTF8() = %q, want unchanged %q", out, in)
	}
}

func TestNormalizeToUTF8_StripsUTF8BOM(t *testing.T) {
	in := append([]byte{0xEF, 0xBB, 0xBF}, []byte("Xin chào")...)

	out, err := NormalizeToUTF8(in)
	if err != nil {
		t.Fatalf("NormalizeToUTF8() error = %v", err)
	}
	if got := string(out); got != "Xin chào" {
		t.Errorf("NormalizeToUTF8() = %q, want %q", got, "Xin chào")
	}
}

func TestNormalizeToUTF8_DecodesUTF16LE(t *testing.T) {
	// "Chào" in UTF-16 LE with BOM.
	in := []byte{0xFF, 0xFE, 'C', 0x00, 'h', 0x00, 0xE0, 0x00, 'o', 0x00}

	out, err := NormalizeToUTF8(in)
	if err != nil {
		t.Fatalf("NormalizeToUTF8() error = %v", err)
	}
	if got := string(out); got != "Chào" {
		t.Errorf("NormalizeToUTF8() = %q, want %q", got, "Chào")
	}
}

// Windows-1258 fixtures are written as explicit bytes rather than produced with
// the encoder, because the code page sits between NFC and NFD and neither form
// encodes cleanly: vowel+circumflex/horn are precomposed (ô = 0xF4, â = 0xE2)
// while the five tone marks stay combining. "ố" is therefore 0xF4 0xEC, not a
// single byte, and NFD would wrongly split "ô" into o + combining circumflex.
const (
	w1258CombiningGrave    = 0xCC // U+0300
	w1258CombiningAcute    = 0xEC // U+0301
	w1258CombiningDotBelow = 0xF2 // U+0323
	w1258OCircumflex       = 0xF4 // ô
	w1258ACircumflex       = 0xE2 // â
)

func TestNormalizeToUTF8_DecodesVietnameseWindows1258(t *testing.T) {
	// "Tôi rất vui"
	encoded := []byte{
		'T', w1258OCircumflex, 'i', ' ',
		'r', w1258ACircumflex, w1258CombiningAcute, 't', ' ',
		'v', 'u', 'i',
	}
	want := "Tôi rất vui"

	out, err := NormalizeToUTF8(encoded)
	if err != nil {
		t.Fatalf("NormalizeToUTF8() error = %v", err)
	}

	// Compare against the NFC form, which is what the function guarantees.
	if got, wantNFC := string(out), string(norm.NFC.Bytes([]byte(want))); got != wantNFC {
		t.Errorf("NormalizeToUTF8() = %q, want %q", got, wantNFC)
	}
}

func TestNormalizeToUTF8_ResultIsAlwaysNFC(t *testing.T) {
	// "chào" written with a combining grave accent instead of the composed rune.
	decomposed := "chào"

	out, err := NormalizeToUTF8([]byte(decomposed))
	if err != nil {
		t.Fatalf("NormalizeToUTF8() error = %v", err)
	}
	if got := string(out); got != "chào" {
		t.Errorf("NormalizeToUTF8() = %q, want composed %q", got, "chào")
	}
}

// NormalizeToUTF8 deliberately does not try to reject non-subtitle content:
// ASCII control bytes are valid UTF-8, and single-byte code pages map almost
// every byte to something. Deciding whether the text is actually a subtitle is
// the cue validator's job, which is where binary input gets turned away.
func TestNormalizeToUTF8_LeavesContentJudgementToTheValidator(t *testing.T) {
	in := make([]byte, 64)
	for i := range in {
		in[i] = byte(i % 0x20)
	}

	out, err := NormalizeToUTF8(in)
	if err != nil {
		t.Fatalf("NormalizeToUTF8() error = %v, want control bytes passed through as valid UTF-8", err)
	}
	if len(out) != len(in) {
		t.Errorf("NormalizeToUTF8() len = %d, want %d", len(out), len(in))
	}
}

func TestNormalizeToUTF8_ReportsUndecodableInput(t *testing.T) {
	// 0x81 and 0x8D are unmapped in both Windows-1252 and Windows-1258, and the
	// byte string is not valid UTF-8 either, so no candidate can decode it.
	in := []byte{0x81, 0x8D, 0x8F, 0x90, 0x9D}

	if _, err := NormalizeToUTF8(in); !errors.Is(err, ErrUnknownEncoding) {
		t.Fatalf("NormalizeToUTF8() error = %v, want ErrUnknownEncoding", err)
	}
}

func TestNormalizeToUTF8_PreservesSubtitleStructure(t *testing.T) {
	// Two cues where only the dialogue is Windows-1258; timing lines are ASCII
	// and must survive byte-for-byte.
	var encoded []byte
	encoded = append(encoded, "1\n00:00:01,000 --> 00:00:04,000\n"...)
	// "Dòng một"
	encoded = append(encoded, 'D', 'o', w1258CombiningGrave, 'n', 'g', ' ',
		'm', w1258OCircumflex, w1258CombiningDotBelow, 't')
	encoded = append(encoded, "\n\n2\n00:00:05,000 --> 00:00:07,000\n"...)
	encoded = append(encoded, "Dong hai\n"...)

	out, err := NormalizeToUTF8(encoded)
	if err != nil {
		t.Fatalf("NormalizeToUTF8() error = %v", err)
	}
	got := string(out)

	if !strings.Contains(got, "00:00:01,000 --> 00:00:04,000") {
		t.Errorf("timing line lost during conversion: %q", got)
	}
	if strings.Count(got, "\n\n") != 1 {
		t.Errorf("cue separation lost during conversion: %q", got)
	}
}
