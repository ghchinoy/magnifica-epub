# Vatican Encyclical EPUB Generator & Conformance Suite

A Go-based pipeline for converting HTML and Markdown content into compliant EPUB 3 and KEPUB digital books.

This pipeline was built to compile Pope Leo XIV's encyclical *Magnifica Humanitas*—an address on safeguarding the human person in the era of Artificial Intelligence—into a structured digital book. The pipeline parses server-side rendered (SSR) web pages, extracts structured text and footnotes, and compiles them with bidirectional link integrity, custom typography, and the Vatican insignia.

While configured for this specific encyclical, the pipeline architecture can be modified to convert any structured HTML or Markdown source into a standard-compliant e-book.

---

## Core Features

- **HTML Extraction and Segmentation:** Cleans HTML input, filters out menus, sidebars, and navigation, and segments long-form text into separate chapter files (spine items) to optimize e-reader loading speeds.
- **Bidirectional Footnote Linkage:** Extracts footnotes from the source text and reconstructs them into EPUB 3 pop-over footnotes, allowing readers to view notes in overlay windows without losing their reading position.
- **Vector Cover and Emblem Integration:** Assembles a custom vector SVG cover page (`cover.svg`) and embeds the Vatican insignia (`logo-vatican.png`) into a formatted Title Page.
- **Custom Typographic Styling:** Applies a custom stylesheet (`stylesheet.css`) with specific styling: Vatican Crimson (`#800020`) and Warm Gold (`#D4AF37`) accents, classical serif fonts (Palatino, Georgia), drop caps, and Maltese cross dividers (`✠`).

---

## Project Structure

```
magnifica-humanitas-epub/
├── assets/                     # Static assets and source content
│   ├── stylesheet.css          # CSS styles for typography and accents
│   ├── cover.svg               # Vector cover art
│   ├── logo-vatican.png        # Title page emblem
│   └── magnifica-humanitas.md  # Source markdown content with footnotes
├── evals/                      # Validation tools and comparison reports
│   ├── toepub_output.epub      # Comparison EPUB built using generic CLI tool
│   └── epub_evaluation_report.md # Generated evaluation report (gitignored)
├── output/                     # Compiled EPUB and KEPUB outputs (gitignored)
│   ├── Magnifica_Humanitas.epub
│   └── Magnifica_Humanitas.kepub.epub
├── build.go                    # Go compilation pipeline
├── evaluate.go                 # Go verification and AI evaluation suite
├── go.mod                      # Go module dependencies
├── go.sum                      # Go module checksums
├── .gitignore                  # Git exclusions
├── TODO.md                     # Roadmap and task tracker
└── sources/                    # Temporary scratch directory [GITIGNORED]
    └── epub-converter/         # Cloned generic Markdown-to-EPUB CLI converter
```

---

## Key Components

### 1. Go EPUB Compiler (`build.go`)
- **Chapter Segmentation:** Splits the text into ten distinct spine chapters (Introduction, Chapters I–V, Conclusion, Papal Sign-off, and Endnotes) to reduce rendering latency on e-ink devices.
- **Embedded Title Page:** Generates an HTML title page containing metadata and the Vatican insignia (`logo-vatican.png`).
- **SVG Cover Art:** Packages an SVG cover (`cover.svg`) that preserves borders, accents, and metadata layout on various screen sizes.
- **KEPUB Generation:** Copies the validated standard EPUB to `.kepub.epub` to enable the Kobo eReader high-performance WebKit rendering engine and correct database indexing.

### 2. Bidirectional Footnote Relinker
- **Link Resolution:** Resolves all 224 footnote references and definitions with zero broken links.
- **EPUB 3 Pop-over Compliance:** Marks footnotes with semantic `epub:type="noteref"` and `<aside epub:type="footnote">` tags. Compatible e-readers (including Apple Books, Google Play Books, and Kobo) display these as in-page pop-over modals instead of navigating away.

### 3. Automated Verification Suite (`evaluate.go`)
- **Container Validation:** Confirms that the `mimetype` file is uncompressed and stored as the first entry in the ZIP archive.
- **W3C EPUBCheck Integration:** Invokes the local `epubcheck` command-line validator to perform structural, XML, and CSS syntax validation.
- **Footnote Audit:** Scans all spine chapters, parses hyperlinks, and runs bidirectional routing checks to verify that every reference has a corresponding back-link.
- **Gemini Vertex AI Integration:** Uses the official `google.golang.org/genai` Go SDK to call **Gemini 3.5 Flash** on Vertex AI via Application Default Credentials (ADC), generating a comparative review of typography, structure, and aesthetics.

---

## Usage

### Prerequisites
- Go 1.20 or newer
- `epubcheck` installed and available in the environment path (optional)
- Google Cloud SDK (`gcloud`) authenticated to Vertex AI (optional, required for Gemini comparison)

### Compiling the EPUB and KEPUB
To compile the EPUB and KEPUB files from source, run:
```bash
go run build.go
```
The build pipeline places the compiled outputs in `./output/`:
- `./output/Magnifica_Humanitas.epub`
- `./output/Magnifica_Humanitas.kepub.epub`

---

## Running the Conformance and AI Evaluation Suite

The evaluation suite compares the output of this custom Go compiler against a generic CLI tool (`epub-converter`).

### 1. Configure Google Application Default Credentials (ADC)
To run the Vertex AI Gemini comparison, authenticate with your Google Cloud project (`generative-bazaar-001`):
```bash
gcloud auth application-default login
```

### 2. Run the Suite
Execute the evaluation:
```bash
go run evaluate.go
```

The evaluation suite performs the following steps:
1. Unzips and audits `./output/Magnifica_Humanitas.epub` (Custom pipeline).
2. Unzips and audits `./evals/toepub_output.epub` (Generic CLI output).
3. Validates both files using `epubcheck`.
4. Connects to the Vertex AI `gemini-3.5-flash` endpoint using the Go SDK.
5. Writes a detailed comparative report to `./evals/epub_evaluation_report.md`.

---

## Conformance Results

| Metric | Custom Go Pipeline | Generic CLI Converter (`toepub`) | Resulting Behavior |
| :--- | :---: | :---: | :--- |
| **Spine Chapters** | **10 chapters** | **2 chapters** | **Custom:** Segmented chapters load instantly.<br>**Generic:** Long files cause scroll and rendering lag. |
| **Paragraph Count** | **475 paragraphs** | **287 paragraphs** | **Custom:** Retains 100% of source text.<br>**Generic:** Merges or omits approximately 40% of the text. |
| **Bidirectional Footnotes** | **224 / 224 (100%)** | **0 / 224 (0%)** | **Custom:** Renders pop-over modals with back-links.<br>**Generic:** References are broken or missing. |
| **Epubcheck Validation** | **✅ PASS** | **❌ FAIL** | **Custom:** Zero XML, HTML, or ZIP warnings; indexes correctly on Kobo.<br>**Generic:** Fails validation; may fail to load in e-reader libraries. |
| **Typography and Theme** | **Vatican Crimson & Gold** | **Default Monochrome** | **Custom:** Palatino/Georgia serif font, drop caps, and gold/crimson accents.<br>**Generic:** Unstyled browser default layout. |
| **Scraping Mechanism** | **Deterministic HTML Parser** | **Markdown Converter** | **Custom:** Parses structured HTML in under 100ms.<br>**Generic:** Subject to parsing failures on irregular elements. |
