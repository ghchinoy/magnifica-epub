# Sister Project Optimization and Maintenance Roadmap — STATUS: COMPLETE ✅
> Recommendations for improving the `magnifica-humanitas-epub` pipeline based on discoveries and patterns developed in the `pdf2epub` repository.

---

### Task 1: Migrate `evaluate.go` to the Official Google GenAI Go SDK ⚡️ — **COMPLETED**
*   **Status:** Done.
*   **Details:** Successfully migrated from manual `gcloud` shell calls and raw HTTP requests to the official unified Google GenAI Go SDK (`google.golang.org/genai`).
*   **Result:** Extremely clean, native client configuration using Application Default Credentials (ADC), support for multi-model fallback, and robust JSON generation handling.

---

### Task 2: Integrate `epubcheck` into the Evaluation Suite 🔍 — **COMPLETED**
*   **Status:** Done.
*   **Details:** Programmatically integrated W3C's official `epubcheck` validator utility directly into the `evaluate.go` pipeline.
*   **Result:** Automated XML/ZIP/HTML schema checking on both custom and generic EPUBs, writing diagnostic logs directly to the markdown comparison report.

---

### Task 3: Implement the "Safe-Renamed" KEPUB Pipeline 📖 — **COMPLETED**
*   **Status:** Done.
*   **Details:** Added automated safe-renaming and direct file replication in `build.go` to produce `Magnifica_Humanitas.kepub.epub`.
*   **Result:** Bypasses buggy external conversion tools (which break MathML tags) while correctly triggering Kobo eReaders' high-performance WebKit Access rendering engine.
