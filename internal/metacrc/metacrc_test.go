package metacrc_test
import ("testing"; "github.com/LYH2263/go-meta-journal/internal/metacrc")
func TestChecksumMatch(t *testing.T) {
	data := []byte("meta")
	w := metacrc.Sum(data)
	if !metacrc.Check(data, w) { t.Fatal("mismatch") }
}
