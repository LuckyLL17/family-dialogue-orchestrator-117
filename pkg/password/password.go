package password

import "crypto/sha256"
import "encoding/hex"

func Digest(raw string) string {
	sum := sha256.Sum256([]byte("family-dialogue:" + raw))
	return hex.EncodeToString(sum[:])
}
func Matches(digest, raw string) bool { return digest == Digest(raw) }
