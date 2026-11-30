package room

import "crypto/rand"

// Room codes are short, human-shareable strings like "ABCD". They use an
// alphabet that omits easily-confused characters (no 0/O, 1/I/L) so a code read
// aloud or typed by hand is unambiguous.
const codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// codeLength is how many characters a room code has. 4 characters over a
// 30-symbol alphabet gives ~810k combinations — plenty for the handful of
// concurrent rooms this server will ever hold, while staying easy to type.
const codeLength = 4

// newCode returns a random room code. It uses crypto/rand for unbiased,
// non-sequential codes (so codes are not guessable in order). The modulo bias
// is negligible here and acceptable for a non-security identifier.
func newCode() string {
	b := make([]byte, codeLength)
	_, _ = rand.Read(b)
	out := make([]byte, codeLength)
	for i, v := range b {
		out[i] = codeAlphabet[int(v)%len(codeAlphabet)]
	}
	return string(out)
}
