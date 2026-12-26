package converter

import "testing"

func TestByteConversionsDoNotAlias(t *testing.T) {
	source := []byte("网盘\x00\xff")
	str := ToString(source)
	source[0] = 'x'
	if str != "网盘\x00\xff" {
		t.Fatal("string changed when the original bytes were modified")
	}
	for _, convert := range []func(string) []byte{ToBytes, ToBytesUnsafe} {
		buf := convert(str)
		if string(buf) != str {
			t.Fatal("conversion changed the bytes")
		}
		buf[0] = 'y'
		if str != "网盘\x00\xff" {
			t.Fatal("writing the returned bytes modified the string")
		}
	}
}
