# Socratic Papers

A CLI tool for managing academic papers with spaced repetition using the Leitner system and AI-generated quizzes via Google Gemini.

## Features

- 📚 **Paper Management**: Track PDFs with DOI-based indexing
- 📝 **Versioned Notes**: Create and manage multiple versions of your paper notes
- 🗂️ **Leitner System**: 3-box spaced repetition for optimal review scheduling
- 🤖 **AI Quizzes**: Generate comprehension questions using Google Gemini
- 💅 **Beautiful TUI**: Terminal user interface built with Bubbletea

## Installation

```bash
go build -o socratic-papers ./cmd/socratic-papers
# Optionally move to PATH
sudo mv socratic-papers /usr/local/bin/
```

## Quick Start

### 1. Initialize a new project

```bash
mkdir my-papers && cd my-papers
socratic-papers init
```

This creates:
- `papers/` - Directory for PDF files
- `papers/index.md` - DOI→ filename mapping table
- `notes/` - Directory for versioned notes
- `.socratic-papers.yaml` - Configuration file

### 2. Add papers

1. Copy your PDF files to `papers/`
2. Edit `papers/index.md`:

```markdown
| DOI | Filename | Title |
|-----|----------|-------|
| 10.1234/example | example.pdf | Example Paper Title |
```

### 3. Configure Gemini API

Set your Gemini API key (get one at [Google AI Studio](https://makersuite.google.com/app/apikey)):

```bash
export GEMINI_API_KEY="your-api-key-here"
```

Or edit `.socratic-papers.yaml`:

```yaml
gemini_api_key: "your-api-key-here"
box_intervals:
  - 1   # Box 1: review after 1 day
  - 3   # Box 2: review after 3 days
  - 7   # Box 3: review after 7 days
editor: nano
quiz_question_count: 3
```

### 4. Launch the CLI

```bash
socratic-papers
```

## Usage

### Main Views

**Paper List (Default)**
- Browse all papers from `papers/index.md`
- See indicators: 📝 (has notes), ⏰ (due for review)
- Press `Enter` to create/view notes
- Press `l` to open Leitner view
- Press `q` to quit

**Leitner View** (Press `l`)
- See papers organized in 3 boxes
- Box colors indicate mastery level:
  - 🔴 Box 1 (Red): Review every 1 day
  - 🟠 Box 2 (Orange): Review every 3 days
  - 🟢 Box 3 (Green): Review every 7 days
- Press `1/2/3` to switch between boxes
- Press `Enter` on a paper to start a quiz

**Quiz Mode**
- Answer questions generated from the PDF and your notes
- Navigate: `Ctrl+N` (next), `Ctrl+P` (previous)
- Submit: `Ctrl+S`
- Cancel: `Ctrl+C`
- After evaluation:
  - Score ≥80%: Promote to next box
  - Score <60%: Demote to Box 1
  - Score 60-80%: Stay in current box

### Note Management

When you select a paper:
1. **View latest note** - Read-only viewer, updates last_visited timestamp
2. **Edit latest note** - Opens in `$EDITOR` (from config or env)
3. **Create new version** - Manually create doi_v2.md, doi_v3.md, etc.
4. **Take quiz** - AI-generated questions based on PDF + notes

### Note Format

Notes are Markdown files with YAML frontmatter:

```markdown
---
doi: 10.1234/example
version: 1
created_at: 2026-03-07T10:00:00Z
last_visited_at: 2026-03-07T15:30:00Z
leitner_box: 2
next_review_date: 2026-03-10T00:00:00Z
last_quiz_score: 0.85
---

# Notes for Example Paper

## Key Concepts
- Concept 1
- Concept 2

## Questions
- What is the main contribution?
```

## Commands

```bash
socratic-papers              # Launch interactive TUI
socratic-papers init [dir]   # Initialize project
socratic-papers leitner      # Open Leitner view directly
socratic-papers help         # Show help
```

## Project Structure

```
.
├── papers/
│   ├── index.md           # DOI→ filename mapping
│   ├── paper1.pdf
│   └── paper2.pdf
├── notes/
│   ├── 10.1234_example_v1.md
│   ├── 10.1234_example_v2.md
│   └── 10.5678_another_v1.md
└── .socratic-papers.yaml  # Configuration
```

## Configuration Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `gemini_api_key` | string | `$GEMINI_API_KEY` | Google Gemini API key |
| `box_intervals` | []int | `[1, 3, 7]` | Days between reviews for each box |
| `editor` | string | `$EDITOR` or `vim` | Editor for notes |
| `quiz_question_count` | int | `5` | Number of questions per quiz |

## How the Leitner System Works

1. **New notes start in Box 1** (review after 1 day)
2. **After each quiz:**
   - Good performance (≥80%): Move to next box
   - Poor performance (<60%): Back to Box 1
   - Medium (60-80%): Stay in current box
3. **Review scheduling:**
   - Box 1: Every day
   - Box 2: Every 3 days
   - Box 3: Every 7 days (mastered)

## Troubleshooting

**"No text content found in PDF"**
- The PDF might be image-based (scanned document)
- Solution: Try OCR or enter notes manually

**"Gemini API key is required"**
- Set `GEMINI_API_KEY` environment variable
- Or add to `.socratic-papers.yaml`

**"Not in a Socratic Papers workspace"**
- Run `socratic-papers init` first
- Or navigate to a directory with `.socratic-papers.yaml`

## Development

### Build from source

```bash
git clone <repository>
cd socratic-papers
go mod download
go build -o socratic-papers ./cmd/socratic-papers
```

### Project layout

```
├── cmd/socratic-papers/    # Main entry point
├── internal/
│   ├── commands/           # Init, workspace loading
│   ├── config/             # Configuration management
│   ├── gemini/             # Gemini API client
│   ├── models/             # Data structures (Paper, Note, Leitner)
│   ├── pdf/                # PDF text extraction
│   ├── storage/            # Frontmatter parsing, file I/O
│   └── tui/                # Bubbletea UI components
└── go.mod
```

## Dependencies

- [Bubbletea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Terminal styling
- [Google Generative AI Go](https://github.com/google/generative-ai-go) - Gemini SDK
- [pdfcpu](https://github.com/pdfcpu/pdfcpu) - PDF processing
- [yaml.v3](https://gopkg.in/yaml.v3) - YAML parsing

## License

MIT

## Contributing

Pull requests welcome! Please ensure:
1. Code builds successfully
2. Follow existing patterns
3. Update README if needed

## Roadmap

- [ ] Export quiz history to CSV
- [ ] Support for multiple paper collections
- [ ] Import from Zotero/Mendeley
- [ ] Sync notes across devices
- [ ] Mobile companion app
- [ ] Support for other LLM providers (OpenAI, Anthropic)
