package chardet

import "testing"

func TestLatin2Recognizers(t *testing.T) {
	for _, r := range []*recognizerSingleByte{
		newRecognizer_8859_2_cs(),
		newRecognizer_8859_2_hu(),
		newRecognizer_8859_2_pl(),
		newRecognizer_8859_2_ro(),
	} {
		for _, test := range []struct {
			input string
			want  string
		}{
			{"text", "ISO-8859-2"},
			{"\x93text\x94", "windows-1250"},
		} {
			got := r.Match(newRecognizerInput([]byte(test.input), false))
			if got.Charset != test.want {
				t.Errorf("%s: got %s, want %s", got.Language, got.Charset, test.want)
			}
		}
	}
}
