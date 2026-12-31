package ffhelp_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/peterbourgon/ff/v4/ffhelp"
)

func TestHelpWriterByteCounts(t *testing.T) {
	t.Parallel()

	plain := ffhelp.Section{Title: "PLAIN", Lines: []string{"first"}}
	columns := ffhelp.Section{
		Title: "COLUMNS", Lines: []string{"a	short", "long	second"}, LineColumns: true,
	}
	for _, tc := range []struct {
		name   string
		writer io.WriterTo
		want   string
	}{
		{"empty help", ffhelp.Help{}, ""},
		{"plain", plain, "PLAIN\nfirst\n"},
		{"columns", columns, "COLUMNS\na      short\nlong   second\n"},
		{"help", ffhelp.Help{plain, columns}, "PLAIN\nfirst\n\nCOLUMNS\na      short\nlong   second\n"},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var output bytes.Buffer
			n, err := tc.writer.WriteTo(&output)
			if err != nil || n != int64(output.Len()) || output.String() != tc.want {
				t.Fatalf("WriteTo = (%d, %v), output %q; want (%d, nil), output %q", n, err, output.String(), len(tc.want), tc.want)
			}
			for _, limit := range []int{0, 1, 7, 12, 13} {
				if limit >= len(tc.want) {
					continue
				}
				w := &limitedHelpWriter{remaining: limit}
				n, err := tc.writer.WriteTo(w)
				if !errors.Is(err, io.ErrShortWrite) || n != int64(limit) {
					t.Errorf("WriteTo with limit %d = (%d, %v); want (%d, %v)", limit, n, err, limit, io.ErrShortWrite)
				}
			}
		})
	}
}

type limitedHelpWriter struct {
	remaining int
}

func (w *limitedHelpWriter) Write(p []byte) (int, error) {
	n := min(len(p), w.remaining)
	w.remaining -= n
	if n < len(p) {
		return n, io.ErrShortWrite
	}
	return n, nil
}
