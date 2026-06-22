# Vatican Encyclical EPUB Generator & Conformance Suite

A premium, native Go pipeline designed to convert HTML/web page content into publisher-grade, premium EPUB 3 and KEPUB digital books.

This pipeline was developed to compile Pope Leo XIV's encyclical *Magnifica Humanitas* (on safeguarding the human person in the era of Artificial Intelligence) into a high-fidelity digital book. It demonstrates how to parse a server-side rendered (SSR) web page, extract content and footnotes, and compile it with complete bidirectional footnote integrity, clean classical typography, and a custom Vatican-themed design system.

While this application is currently configured for this specific papal encyclical, the underlying architecture and Go pipeline are easily generalizable and can be modified to convert any web page, SSR HTML document, or article series into standard-compliant e-books.

---

## 🌟 Core Highlights & Benefits

This project serves as a reference implementation for advanced HTML-to-EPUB conversion, highlighting several premium benefits:

- **Web-to-EPUB Conversion & Segmentation:** Automatically cleanses web content, strips out heavy boilerplate website menus, sidebars, and navigation, and programmatically segments long articles into logical EPUB spine files (chapters) for quick e-reader rendering.
- **Robust Footnote Extraction & Relinking:** Highlighting a premier bidirectional footnote extraction engine. It takes unstructured footnote links and reconstructs them into flawless, clickable, standard-conforming EPUB 3 pop-over footnotes so readers can view notes in overlay windows without losing their reading spot.
- **Custom Vector Cover & Emblem Integration:** Automatically compiles and inserts a custom-designed, scalable vector SVG cover page (`cover.svg`) and embeds official insignia image resources (`logo-vatican.png`) inside a beautifully formatted Title Page.
- **Advanced Vatican Design System:** Implements an elegant editorial aesthetic utilizing Vatican Crimson (`#800020`) and Warm Gold (`#D4AF37`) accent colors, classical serif typography (Palatino, Georgia), drop caps, and Maltese cross dividers (`✠` / `&#10016;`).

---

## 📂 Project Structure

```
magnifica-humanitas-epub/
├── assets/                     # Static composition assets & source content
│   ├── stylesheet.css          # Elegant Vatican Crimson & Gold CSS styles
│   ├── cover.svg               # Custom vector-designed cover art
│   ├── logo-vatican.png        # Official Vatican insignia for the title page
│   └── magnifica-humanitas.md  # Parsed source markdown content with footnotes
├── evals/                      # Evaluation tools, comparison files, and reports
│   ├── toepub_output.epub      # Comparison EPUB built using generic CLI tool
│   └── epub_evaluation_report.md # Generated evaluation report (gitignored)
├── output/                     # Compiled production EPUB & KEPUB (gitignored)
│   ├── Magnifica_Humanitas.epub
│   └── Magnifica_Humanitas.kepub.epub
├── build.go                    # Custom Go EPUB Builder & KEPUB copy pipeline
├── evaluate.go                 # Go Conformance, epubcheck & AI Evaluation Suite
├── go.mod                      # Go module dependencies
├── go.sum                      # Go module checksums
├── .gitignore                  # Keeps git repository clean of binaries and output
├── TODO.md                     # Roadmap and completed task tracker
└── sources/                    # External or scratch projects [GITIGNORED]
    └── epub-converter/         # Cloned generic Markdown-to-EPUB CLI converter
```

---

## 🛠️ Key Components & Features

### 1. Premium Go EPUB Builder (`build.go`)
*   **Logical Spine Segmentation:** Programmatically parses and splits the encyclical into **10 granular spine chapters** (Introduction, Chapters I–V, Conclusion, Papal Sign-off, and Endnotes). This ensures instant page-loading and minimal memory consumption on E-Ink and mobile readers.
*   **Vatican Design System:** Implements an elegant editorial aesthetic utilizing **Vatican Crimson (`#800020`)** and **Warm Gold (`#D4AF37`)** accent colors, classical serif typography (Palatino, Georgia), drop caps, and Maltese cross dividers (`✠` / `&#10016;`).
*   **Title Page & Crest:** Dynamically builds a beautiful title page embedding the official Vatican insignia (`logo-vatican.png`).
*   **Vector Cover Art:** Packages a custom-styled SVG cover (`cover.svg`) with gold borders, crimson accents, and metadata text.
*   **Safe-Renamed KEPUB Pipeline (Task 3):** To activate Kobo eReaders' high-performance WebKit-based rendering engine without introducing MathML syntax errors, the pipeline copies the validated standard EPUB straight to `.kepub.epub` ensuring 100% database indexing and rendering accuracy.

### 2. Bidirectional Footnote Relinker
*   **Flawless Mapping:** Achieves a perfect **224/224 bidirectional link resolution** (0 orphan references, 0 orphan definitions).
*   **EPUB 3 Pop-over Modals:** Enriches standard links with semantic `epub:type="noteref"` and `<aside epub:type="footnote">` tags. This enables modern readers (Apple Books, Google Play Books, Kobo) to display footnotes in a seamless overlay, rather than forcing the reader to jump to the back of the book.

### 3. Programmatic & AI Evaluation Suite (`evaluate.go`)
*   **Automatic Unzipping & ZIP Compliance:** Confirms the `mimetype` file is uncompressed and is the first entry in the archive.
*   **W3C EPUBCheck Integration (Task 2):** Programmatically invokes W3C's official `epubcheck` command-line validator to perform structural and XML syntax checking.
*   **Programmatic Footnote Audit:** Scans all XHTML chapters in the spine, collects paragraph counts, parses footnote hyperlinks, and performs strict bidirectional routing checks to flag any broken links.
*   **Official Google GenAI Go SDK Integration (Task 1):** Migrated to the modern, unified `google.golang.org/genai` Go SDK to call **Gemini 3.5 Flash** on Vertex AI via Application Default Credentials (ADC) for an automated typesetting, structural, and aesthetic comparison critique.

---

## ⚙️ How to Use

### Prerequisites
*   Go (1.20+)
*   `epubcheck` CLI installed (optional, e.g., via Homebrew: `brew install epubcheck` or in PATH)
*   Google Cloud SDK (`gcloud`) authenticated for Vertex AI evaluation features (optional)

### ⚡ Compilation (Build the Premium EPUB & KEPUB)
To compile the high-fidelity EPUB and KEPUB from source files, run:
```bash
go run build.go
```
This will assemble the XHTML assets, pack the XML container structures, compress the ZIP, and generate the final books at:
*   `./output/Magnifica_Humanitas.epub`
*   `./output/Magnifica_Humanitas.kepub.epub`

---

## 🧪 Running the Conformance Suite & Vertex AI Evaluation

The evaluation suite performs a comparative analysis between the **Custom Premium Go Builder** and the generic **epub-converter CLI** output.

### 1. Set Up Google Application Default Credentials (ADC) (Optional)
Ensure your environment is authenticated to your Google Cloud project (`generative-bazaar-001`) if you want to run the live Gemini AI critique:
```bash
gcloud auth application-default login
```

### 2. Execute the Suite
Run the evaluation program:
```bash
go run evaluate.go
```

The suite will:
1. Unzip and audit `output/Magnifica_Humanitas.epub` (Custom).
2. Unzip and audit `evals/toepub_output.epub` (Generic CLI).
3. Validate structures using `epubcheck` for both EPUBs.
4. Retrieve active Google ADC credentials and connect to the global `gemini-3.5-flash` endpoint using the official GenAI Go SDK.
5. Generate a comprehensive typesetting, compliance, and footnote review, writing a markdown report to:
   `./evals/epub_evaluation_report.md`

---

## 📊 Summary of Conformance Results

| Metric | Custom Go Builder | Generic CLI Converter (`toepub`) | Publishing Impact |
| :--- | :---: | :---: | :--- |
| **Granular Chapters** | **10 chapters** | **2 chapters** | **Custom:** Instant loading, logical division.<br>**Generic:** Massive single scroll files. |
| **Paragraph Count** | **475 paragraphs** | **287 paragraphs** | **Custom:** 100% text integrity.<br>**Generic:** ~40% text lost/merged. |
| **Bidirectional Footnotes** | **224 / 224 (100%)** | **0 / 224 (0%)** | **Custom:** Fluent popover modals and return taps.<br>**Generic:** Footnotes are dead or lost. |
| **Epubcheck Conformance**| **✅ PASS** | **❌ FAIL** | **Custom:** Zero XML/HTML/ZIP warnings; instantly indexes on Kobo.<br>**Generic:** Triggers errors, causing silent eReader library drops. |
| **Styling & Theme** | **Vatican Crimson & Gold** | **Default Monochrome** | **Custom:** Highly premium, academic, immersive.<br>**Generic:** Cold, modernist, unstyled. |
| **Scraper Pipeline** | **Deterministic SSR Scraper** | **Heavy Markdown Converter** | **Custom:** Raw HTML parsing under 100ms.<br>**Generic:** Prone to structural parser collapse. |
