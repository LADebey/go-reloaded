# 🛠 Text Processor in Go

This is a **text processing utility** written in Go. It reads a text file, applies a series of transformations (like converting hex/bin numbers, modifying text case, fixing grammar and punctuation), and writes the cleaned result to an output file.

---

## 🚀 Features

The tool performs the following transformations:

- ✅ Convert hexadecimal numbers `(hex)` to decimal
- ✅ Convert binary numbers `(bin)` to decimal
- ✅ Change case of previous words using:
  - `(up)` / `(up, N)` – Convert previous word(s) to uppercase
  - `(low)` / `(low, N)` – Convert previous word(s) to lowercase
  - `(cap)` / `(cap, N)` – Capitalize previous word(s)
- ✅ Fix spacing around punctuation
- ✅ Trim spaces inside single quotes (`' '`)
- ✅ Correct usage of "a" vs "an" based on phonetics

---


