package metacrc
import "hash/crc32"
func Sum(data []byte) uint32 { return crc32.ChecksumIEEE(data) }
func Check(data []byte, want uint32) bool { return Sum(data) == want }
