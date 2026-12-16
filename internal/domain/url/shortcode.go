package url

const (
	// Generation defaults for newly created short codes.
	DefaultShortCodeLength = 7
	ShortCodeAlphabet      = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

	// Validation bounds for resolving short codes.
	// Kept wider than DefaultShortCodeLength so historical codes continue to resolve
	// if generation length changes in the future.
	MinShortCodeLength = 1
	MaxShortCodeLength = 32
)

// validShortCodeBytes is precomputed from ShortCodeAlphabet for O(1) per-byte
// lookup with zero allocations.
var validShortCodeBytes = func() [256]bool {
	var table [256]bool
	for _, char := range ShortCodeAlphabet {
		table[char] = true
	}
	return table
}()

// IsValidShortCode reports whether code matches the accepted short code length
// bounds and alphabet.
func IsValidShortCode(code string) bool {
	if len(code) < MinShortCodeLength || len(code) > MaxShortCodeLength {
		return false
	}

	for _, char := range code {
		if !validShortCodeBytes[char] {
			return false
		}
	}

	return true
}
