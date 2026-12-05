Mozilla PDF.js 6.5.438, Apache-2.0.
Source: https://github.com/mozilla/pdf.js/tree/v6.5.438
Commit: 0a4153349dc473ba950fc17941c5ca7eda43c1de

Browser-only bundles compiled with Rolldown. The Node factories are stubbed,
PDFJSDev constants are resolved at build time, and Mozilla's font, CMap,
image-decoder data and text-layer CSS are included unchanged.

Rebuild from an unmodified checkout at that commit:
`node scripts/build-pdfjs.mjs /path/to/pdf.js`

Fluxus disables PDF JavaScript evaluation and does not create scripting,
attachment, link-action or annotation execution layers.
