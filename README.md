# Go C++ Subset Multi-DFA Lexer

## 1. Instalasi Go (Jika Belum Terinstal)

Unduh dan instal Go dari situs resmi [https://go.dev/dl/](https://go.dev/dl/) atau gunakan package manager sesuai sistem operasi:

- **macOS (Homebrew):**
  ```bash
  brew install go
  ```
- **Windows (winget):**
  ```powershell
  winget install GoLang.Go
  ```
- **Linux (Ubuntu/Debian):**
  ```bash
  sudo apt update && sudo apt install -y golang-go
  ```

Pastikan Go sudah terinstal dengan menjalankan:
```bash
go version
```

## 2. Cara Menjalankan Program

Jalankan perintah berikut dari folder root proyek:

```bash
go run main.go token.go splitter.go dfa.go examples/example.cpp
```

Menjalankan test case lain:
```bash
go run main.go token.go splitter.go dfa.go examples/acc.cpp
go run main.go token.go splitter.go dfa.go examples/rej.cpp
```
