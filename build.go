package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"

	"github.com/go-shiori/go-epub"
)

type Footnote struct {
	Num         string
	Text        string
	ChapterFile string
}

type Paragraph struct {
	Num  string
	Text string
}

type Chapter struct {
	Title       string
	Subheading  string
	Filename    string
	Paragraphs  []Paragraph
	Subheadings []string // tracks subheadings found within the chapter
	RawLines    []string // used for flexible rendering
}

func main() {
	// 1. Open the source markdown file
	mdPath := "assets/magnifica-humanitas.md"
	file, err := os.Open(mdPath)
	if err != nil {
		log.Fatalf("Failed to open markdown file: %v", err)
	}
	defer file.Close()

	// 2. Prepare regexp patterns
	// Patterns for headings and sections
	urlPrefix := "https://www.vatican.va/content/leo-xiv/en/encyclicals/documents/20260515-magnifica-humanitas.html"
	reSectionHeader := regexp.MustCompile(`^https://www\.vatican\.va/content/leo-xiv/en/encyclicals/documents/20260515-magnifica-humanitas\.html([A-Z\s]+)$`)
	
	// Pattern for subheadings: starts with URL prefix followed by text
	reSubheading := regexp.MustCompile(`^https://www\.vatican\.va/content/leo-xiv/en/encyclicals/documents/20260515-magnifica-humanitas\.html([A-Za-z].*)$`)

	// Pattern for numbered paragraphs (e.g., "1. Humanity, created...")
	reNumberedParagraph := regexp.MustCompile(`^(\d+)\.\s+(.*)$`)

	// Pattern for footnote references in body (e.g., "[[1]](url#_ftn1)")
	reFootnoteRef := regexp.MustCompile(`\[\[(\d+)\]\]\(https://www\.vatican\.va/content/leo-xiv/en/encyclicals/documents/20260515-magnifica-humanitas\.html#_ftn\d+\)`)

	// Pattern for footnote definitions in Footnotes section (e.g., "[[1]](url#_ftnref1) Cf...")
	reFootnoteDef := regexp.MustCompile(`^\[\[(\d+)\]\]\(https://www\.vatican\.va/content/leo-xiv/en/encyclicals/documents/20260515-magnifica-humanitas\.html#_ftnref\d+\)\s*(.*)$`)

	// 3. Scan line-by-line and separate into chapters/sections
	scanner := bufio.NewScanner(file)
	
	var chapters []*Chapter
	var currentChapter *Chapter
	var footnotes []Footnote
	footnoteChapterMap := make(map[string]string) // maps footnote number -> chapter filename

	currentSection := "front_matter"

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Check for transitions between sections
		if strings.Contains(line, urlPrefix+"INTRODUCTION") {
			currentSection = "introduction"
			currentChapter = &Chapter{
				Title:    "Introduction",
				Filename: "introduction.xhtml",
			}
			chapters = append(chapters, currentChapter)
			continue
		} else if strings.Contains(line, urlPrefix+"CHAPTER ONE") {
			currentSection = "chapter1"
			currentChapter = &Chapter{
				Title:    "Chapter I",
				Filename: "chapter1.xhtml",
			}
			chapters = append(chapters, currentChapter)
			continue
		} else if strings.Contains(line, urlPrefix+"CHAPTER TWO") {
			currentSection = "chapter2"
			currentChapter = &Chapter{
				Title:    "Chapter II",
				Filename: "chapter2.xhtml",
			}
			chapters = append(chapters, currentChapter)
			continue
		} else if strings.Contains(line, urlPrefix+"CHAPTER THREE") {
			currentSection = "chapter3"
			currentChapter = &Chapter{
				Title:    "Chapter III",
				Filename: "chapter3.xhtml",
			}
			chapters = append(chapters, currentChapter)
			continue
		} else if strings.Contains(line, urlPrefix+"CHAPTER FOUR") {
			currentSection = "chapter4"
			currentChapter = &Chapter{
				Title:    "Chapter IV",
				Filename: "chapter4.xhtml",
			}
			chapters = append(chapters, currentChapter)
			continue
		} else if strings.Contains(line, urlPrefix+"CHAPTER FIVE") {
			currentSection = "chapter5"
			currentChapter = &Chapter{
				Title:    "Chapter V",
				Filename: "chapter5.xhtml",
			}
			chapters = append(chapters, currentChapter)
			continue
		} else if strings.Contains(line, urlPrefix+"CONCLUSION") {
			currentSection = "conclusion"
			currentChapter = &Chapter{
				Title:    "Conclusion",
				Filename: "conclusion.xhtml",
			}
			chapters = append(chapters, currentChapter)
			continue
		} else if currentSection != "front_matter" && currentSection != "footnotes" {
			// Check if we hit the footnote section (e.g., [[1]](url#_ftnref1) or [[2]](...) at the beginning of the line)
			if reFootnoteDef.MatchString(line) {
				currentSection = "footnotes"
			}
		}

		// Parse line depending on current section
		switch currentSection {
		case "front_matter":
			// Ignore web menus and metadata headers, we'll write our own title page
			continue

		case "footnotes":
			// Parse footnote definitions
			submatches := reFootnoteDef.FindStringSubmatch(line)
			if len(submatches) >= 3 {
				num := submatches[1]
				text := submatches[2]
				
				// Look up which chapter referenced this footnote
				chFile, ok := footnoteChapterMap[num]
				if !ok {
					chFile = "introduction.xhtml" // fallback
				}

				footnotes = append(footnotes, Footnote{
					Num:         num,
					Text:        text,
					ChapterFile: chFile,
				})
			}

		default:
			// We are in one of the body chapters (Introduction, Chapters I-V, Conclusion)
			if currentChapter == nil {
				continue
			}

			// Check if line is a subheading within the chapter
			if reSubheading.MatchString(line) && !reSectionHeader.MatchString(line) {
				submatches := reSubheading.FindStringSubmatch(line)
				if len(submatches) >= 2 {
					subText := strings.TrimSpace(submatches[1])
					// Sometimes subheadings are just chapter subheadings or titles
					if strings.Contains(strings.ToUpper(subText), "CHAPTER") || strings.Contains(strings.ToUpper(subText), "INTRODUCTION") || strings.Contains(strings.ToUpper(subText), "CONCLUSION") {
						// Set as chapter subheading/title
						if currentChapter.Subheading == "" {
							currentChapter.Subheading = subText
						} else {
							currentChapter.RawLines = append(currentChapter.RawLines, "SUBHEADING:"+subText)
						}
					} else {
						currentChapter.RawLines = append(currentChapter.RawLines, "SUBHEADING:"+subText)
					}
				}
			} else if reNumberedParagraph.MatchString(line) {
				// Parse numbered paragraph
				submatches := reNumberedParagraph.FindStringSubmatch(line)
				num := submatches[1]
				text := submatches[2]

				// Find footnote references within the paragraph text to map them
				refMatches := reFootnoteRef.FindAllStringSubmatch(text, -1)
				for _, rm := range refMatches {
					fnNum := rm[1]
					footnoteChapterMap[fnNum] = currentChapter.Filename
				}

				currentChapter.Paragraphs = append(currentChapter.Paragraphs, Paragraph{
					Num:  num,
					Text: text,
				})
				currentChapter.RawLines = append(currentChapter.RawLines, "PARA:"+num+": "+text)
			} else {
				// Normal line (sign-offs, special notes, etc.)
				// Map any footnotes here too
				refMatches := reFootnoteRef.FindAllStringSubmatch(line, -1)
				for _, rm := range refMatches {
					fnNum := rm[1]
					footnoteChapterMap[fnNum] = currentChapter.Filename
				}
				currentChapter.RawLines = append(currentChapter.RawLines, "TEXT:"+line)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Error scanning file: %v", err)
	}

	// 4. Clean up Chapter titles/subheadings (vatican web page has duplicates sometimes)
	// We'll clean them up programmatically here
	for _, ch := range chapters {
		if ch.Title == "Chapter I" && ch.Subheading == "" {
			ch.Subheading = "A DYNAMIC APPROACH FAITHFUL TO THE GOSPEL"
		} else if ch.Title == "Chapter II" && ch.Subheading == "" {
			ch.Subheading = "FOUNDATIONS AND PRINCIPLES OF THE SOCIAL DOCTRINE OF THE CHURCH"
		} else if ch.Title == "Chapter III" && ch.Subheading == "" {
			ch.Subheading = "TECHNOLOGY AND DOMINANCE. THE GRANDEUR OF HUMANITY IN LIGHT OF THE PROMISES OF AI"
		} else if ch.Title == "Chapter IV" && ch.Subheading == "" {
			ch.Subheading = "SAFEGUARDING HUMANITY AT A TIME OF TRANSFORMATION. TRUTH, WORK, FREEDOM"
		} else if ch.Title == "Chapter V" && ch.Subheading == "" {
			ch.Subheading = "THE CULTURE OF POWER AND THE CIVILIZATION OF LOVE"
		}
	}

	// 5. Initialize the EPUB creation
	title := "Magnifica Humanitas"
	e, err := epub.NewEpub(title)
	if err != nil {
		log.Fatalf("Failed to initialize EPUB: %v", err)
	}

	e.SetAuthor("Pope Leo XIV")
	e.SetLang("en")
	e.SetDescription("ENCYCLICAL LETTER MAGNIFICA HUMANITAS OF HIS HOLINESS POPE LEO XIV ON SAFEGUARDING THE HUMAN PERSON IN THE TIME OF ARTIFICIAL INTELLIGENCE")

	// 6. Add Stylesheet and Images to the EPUB
	cssPath, err := e.AddCSS("assets/stylesheet.css", "stylesheet.css")
	if err != nil {
		log.Fatalf("Failed to add stylesheet: %v", err)
	}

	logoPath, err := e.AddImage("assets/logo-vatican.png", "logo-vatican.png")
	if err != nil {
		log.Fatalf("Failed to add Vatican logo: %v", err)
	}

	coverPath, err := e.AddImage("assets/cover.svg", "cover.svg")
	if err != nil {
		log.Fatalf("Failed to add cover SVG: %v", err)
	}

	err = e.SetCover(coverPath, "")
	if err != nil {
		log.Fatalf("Failed to set cover: %v", err)
	}

	// 7. Cover page is automatically generated by SetCover above, so we do not need to manually add cover.xhtml.

	// 8. Write the Title Page section
	titleXhtml := fmt.Sprintf(`
<div class="title-page">
	<img class="title-logo" src="%s" alt="Vatican Emblem" />
	<div class="title-pope">Pope Leo XIV</div>
	<div class="title-main">%s</div>
	<div class="section-divider">&#10016;</div>
	<div class="title-sub">ENCYCLICAL LETTER ON SAFEGUARDING THE HUMAN PERSON IN THE TIME OF ARTIFICIAL INTELLIGENCE</div>
	<div class="title-date">15 MAY 2026</div>
</div>`, logoPath, strings.ToUpper(title))
	_, err = e.AddSection(titleXhtml, "Title Page", "title.xhtml", cssPath)
	if err != nil {
		log.Fatalf("Failed to add Title Page section: %v", err)
	}

	// 9. Write each parsed Chapter section to EPUB
	for _, ch := range chapters {
		var bodyBuilder strings.Builder

		// Add custom styled chapter header
		bodyBuilder.WriteString("<div class=\"chapter-header\">\n")
		bodyBuilder.WriteString(fmt.Sprintf("  <h1>%s</h1>\n", ch.Title))
		if ch.Subheading != "" {
			bodyBuilder.WriteString(fmt.Sprintf("  <h2>%s</h2>\n", ch.Subheading))
		}
		bodyBuilder.WriteString("  <div class=\"section-divider\">&#10016;</div>\n")
		bodyBuilder.WriteString("</div>\n\n")

		isFirstPara := true
		for _, rawLine := range ch.RawLines {
			if strings.HasPrefix(rawLine, "SUBHEADING:") {
				subText := strings.TrimPrefix(rawLine, "SUBHEADING:")
				bodyBuilder.WriteString(fmt.Sprintf("<h3>%s</h3>\n", formatMarkdownToHTML(subText)))
			} else if strings.HasPrefix(rawLine, "PARA:") {
				rest := strings.TrimPrefix(rawLine, "PARA:")
				parts := strings.SplitN(rest, ": ", 2)
				if len(parts) == 2 {
					num := parts[0]
					paraText := parts[1]

					// Check if there are blockquotes (usually starting with double-quotes or a particular layout)
					// In some Vatican markdown, blockquotes are not explicit, but they are normal paragraphs.
					// We'll convert footnotes references and markdown links to proper HTML
					// Bidirectional Footnotes replacements (do this BEFORE formatMarkdownToHTML to prevent link destruction)
					paraTextClean := reFootnoteRef.ReplaceAllString(paraText, `<a href="footnotes.xhtml#fn${1}" id="fnref${1}" class="footnote-link">[${1}]</a>`)
					paraTextClean = formatMarkdownToHTML(paraTextClean)

					classStr := ""
					if isFirstPara {
						classStr = ` class="first-p"`
						isFirstPara = false
					}

					// Wrap the first letter of paragraph 1 (or paragraph 17, 46, etc. depending on chapter start) in drop-cap if it's the very first paragraph of the chapter
					if num == "1" || num == "17" || num == "46" || num == "92" || num == "131" || num == "184" || num == "240" {
						// Extract first character for drop cap
						if len(paraTextClean) > 0 {
							firstChar := string([]rune(paraTextClean)[0])
							restOfText := string([]rune(paraTextClean)[1:])
							// Clean the drop-cap check
							bodyBuilder.WriteString(fmt.Sprintf(`<p class="first-p"><span class="drop-cap">%s</span><span class="paragraph-num">%s.</span> %s</p>`+"\n", firstChar, num, restOfText))
						} else {
							bodyBuilder.WriteString(fmt.Sprintf(`<p%s><span class="paragraph-num">%s.</span> %s</p>`+"\n", classStr, num, paraTextClean))
						}
					} else {
						bodyBuilder.WriteString(fmt.Sprintf(`<p%s><span class="paragraph-num">%s.</span> %s</p>`+"\n", classStr, num, paraTextClean))
					}
				}
			} else if strings.HasPrefix(rawLine, "TEXT:") {
				textVal := strings.TrimPrefix(rawLine, "TEXT:")
				if textVal == "" {
					continue
				}
				textValClean := reFootnoteRef.ReplaceAllString(textVal, `<a href="footnotes.xhtml#fn${1}" id="fnref${1}" class="footnote-link">[${1}]</a>`)
				textValClean = formatMarkdownToHTML(textValClean)
				
				// Bold center name (LEO PP. XIV) or date
				if textValClean == "LEO PP. XIV" {
					bodyBuilder.WriteString(fmt.Sprintf(`<p style="text-align: center; font-weight: bold; margin-top: 2em; letter-spacing: 2px;">%s</p>`+"\n", textValClean))
				} else if strings.Contains(textValClean, "Given in Rome") {
					bodyBuilder.WriteString(fmt.Sprintf(`<p style="text-align: center; font-style: italic; margin-top: 3em;">%s</p>`+"\n", textValClean))
				} else {
					bodyBuilder.WriteString(fmt.Sprintf(`<p>%s</p>`+"\n", textValClean))
				}
			}
		}

		_, err = e.AddSection(bodyBuilder.String(), ch.Title, ch.Filename, cssPath)
		if err != nil {
			log.Fatalf("Failed to add section %s: %v", ch.Title, err)
		}
	}

	// 10. Write the Footnotes section to EPUB
	var fnBuilder strings.Builder
	fnBuilder.WriteString("<div class=\"chapter-header\">\n")
	fnBuilder.WriteString("  <h1>Footnotes</h1>\n")
	fnBuilder.WriteString("  <div class=\"section-divider\">&#10016;</div>\n")
	fnBuilder.WriteString("</div>\n\n")

	for _, fn := range footnotes {
		textClean := formatMarkdownToHTML(fn.Text)
		
		// Map back link to the body chapter that referenced it
		fnBuilder.WriteString(fmt.Sprintf(
			`<p id="fn%s" class="footnote-item"><a href="%s#fnref%s" class="footnote-back">&#8593; [%s]</a> %s</p>`+"\n",
			fn.Num, fn.ChapterFile, fn.Num, fn.Num, textClean,
		))
	}

	_, err = e.AddSection(fnBuilder.String(), "Footnotes", "footnotes.xhtml", cssPath)
	if err != nil {
		log.Fatalf("Failed to add Footnotes section: %v", err)
	}

	// 11. Compile and write the EPUB file
	if err := os.MkdirAll("output", 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	outputFile := "output/Magnifica_Humanitas.epub"
	err = e.Write(outputFile)
	if err != nil {
		log.Fatalf("Failed to write EPUB file: %v", err)
	}

	fmt.Printf("\nSuccess! Premium EPUB created successfully: %s\n", outputFile)

	// 12. Copy standard EPUB straight to KEPUB.EPUB to force Kobo WebKit loading safely (Task 3)
	kepubFile := "output/Magnifica_Humanitas.kepub.epub"
	inputBytes, err := os.ReadFile(outputFile)
	if err != nil {
		log.Fatalf("Failed to read standard EPUB: %v", err)
	}
	err = os.WriteFile(kepubFile, inputBytes, 0644)
	if err != nil {
		log.Fatalf("Failed to write KEPUB file: %v", err)
	}
	fmt.Printf("Success! Safe-Renamed KEPUB created successfully: %s\n", kepubFile)
}

// Helper to convert basic markdown (bold, italics, single/nested links) to clean HTML
func formatMarkdownToHTML(text string) string {
	// Convert markdown bold **text** to <strong>text</strong>
	reBold := regexp.MustCompile(`\*\*([^*]+)\*\*`)
	text = reBold.ReplaceAllString(text, `<strong>$1</strong>`)

	// Convert markdown italic *text* to <em>text</em>
	reItalic1 := regexp.MustCompile(`\*([^*]+)\*`)
	text = reItalic1.ReplaceAllString(text, `<em>$1</em>`)

	// Clean up nested brackets, e.g., [Pope [Leo XIII](url)](url)
	// We scan for innermost brackets [Leo XIII](url) and replace with just the text "Leo XIII"
	// before applying general link conversion. This simplifies the markup elegantly.
	reNested := regexp.MustCompile(`\[([^\[\]]+)\]\(https://www\.vatican\.va/[^)]+\)`)
	for reNested.MatchString(text) {
		text = reNested.ReplaceAllString(text, "$1")
	}

	// Convert remaining single markdown links [text](url) to <a href="url">text</a>
	// Ensure we handle external links gracefully
	reLink := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	text = reLink.ReplaceAllString(text, `<a href="$2">$1</a>`)

	// Normalize whitespace
	text = strings.ReplaceAll(text, " ", " ") // replace non-breaking spaces

	return text
}
