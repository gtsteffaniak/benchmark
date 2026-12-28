package fnv

const Offset uint64 = 0xcbf29ce484222325
const Prime uint64 = 0x100000001b3

func Bytes(data []byte) uint64 {
	h := Offset
	for _, b := range data {
		h ^= uint64(b)
		h *= Prime
	}
	return h
}

func U64(h, x uint64) uint64 {
	h ^= x
	for shift := 0; shift < 64; shift += 8 {
		b := (x >> shift) & 0xff
		h ^= b
		h *= Prime
	}
	return h
}

func Str(h uint64, s string) uint64 {
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= Prime
	}
	return h
}