package hashid

import (
	"crypto/sha256"
	"time"
)

const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
const alphabetLen uint64 = 62 // 62 characters in alphabet

type Generator struct {
	salt []byte
	now  func() time.Time
}

// NewGenerator must match the call in main.go: NewGenerator(string, func() time.Time)
func NewGenerator(salt string, now func() time.Time) *Generator {
	if now == nil {
		now = time.Now
	}
	return &Generator{
		salt: []byte(salt),
		now:  now,
	}
}

// Generate must match the IDGenerator interface: Generate(string, int) string
func (g *Generator) Generate(input string, length int) string {
	if length <= 0 {
		length = 8
	}

	// salt + input + timestamp → hash
	data := make([]byte, 0, len(g.salt)+len(input)+8)
	data = append(data, g.salt...)
	data = append(data, input...)

	ts := g.now().UnixNano()
	for i := 0; i < 8; i++ {
		data = append(data, byte(ts&0xff))
		ts >>= 8
	}

	sum := sha256.Sum256(data)

	var v uint64
	for i := 0; i < 8; i++ {
		v = (v << 8) | uint64(sum[i])
	}

	return encode(v, length)
}

func encode(v uint64, length int) string {
	if length <= 0 {
		length = 8
	}

	out := make([]byte, length)

	for i := 0; i < length; i++ {
		idx := v % alphabetLen        // 0..61
		out[i] = alphabet[int(idx)]   // safe cast
		v /= alphabetLen
	}

	return string(out)
}
