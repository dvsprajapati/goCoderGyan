We need rune in Go because Go strings are stored as UTF-8 bytes, and 1 character is not always 1 byte.
So rune helps you handle Unicode characters correctly

👉 Rune is needed because Go strings are UTF-8 bytes, and rune allows correct handling of Unicode characters like Hindi/Emoji for slicing, counting, and iteration.

What is rune in Go?
👉 rune is an alias for int32, used to represent a Unicode code point. type rune = int32
So when you see rune, think:
“This is a Unicode character, not a byte.”

Why does Go need rune?

Because Go strings are UTF-8 encoded.
UTF-8 characters can be 1–4 bytes
byte → 1 byte (uint8)
rune → 1 Unicode character

Converting between string, rune, byte

String → rune slice 
runes := []rune("你好")

Rune → string
s := string('你')

Byte vs rune conversion
[]byte("Go")   // bytes
[]rune("Go")   // runes

Performance note
    rune processing is slower than byte
    Use byte when:
        ASCII only
        Performance critical
    Use rune when:
        User text
        Internationalization
        Unicode correctness

Interview one-liner 🧠
“A rune in Go represents a Unicode code point and is an alias for int32, used to safely handle UTF-8 characters in strings.”