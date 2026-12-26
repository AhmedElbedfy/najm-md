package fsguard

import "crypto/sha256"

// Sum is the SHA-256 used for conflict checks in WriteFileAtomic.
func Sum(b []byte) [32]byte { return sha256.Sum256(b) }
