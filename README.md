# Godoc-gen

A tiny Go CLI tool to convert any webpage into an **EPUB** file — perfect for offline reading or syncing with your **Kindle**.

---

## 🚀 Features

- Fetches and cleans webpage content.
- Converts HTML to valid **EPUB 3** format.
- Supports metadata (title, author, description).
- Handles multi-page or single-article extraction.

---

## 🧰 Installation

```bash
git clone https://github.com/sancg/godoc-gen.git
cd godoc-gen
go mod tidy
go build -o <name>
```

💡 Usage

```bash
./epubify https://go.dev/doc/effective_go -o effective_go.epub
```

| Flag | Description                             | Example               |
| ---- | --------------------------------------- | --------------------- |
| `-o` | Output file name                        | `-o article.epub`     |
| `-t` | Set title manually                      | `-t "Effective Go"`   |
| `-a` | Set author name                         | `-a "Google Go Team"` |
| `-c` | Clean HTML content (strip ads, scripts) | `-c`                  |
