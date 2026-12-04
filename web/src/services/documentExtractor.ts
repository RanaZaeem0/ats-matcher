export interface ExtractedDocument {
  text: string;
  fileName: string;
  fileType: 'pdf' | 'docx' | 'text';
  pageCount?: number;
  wordCount: number;
}

export class DocumentExtractionError extends Error {
  readonly code: string;

  constructor(code: string, message: string) {
    super(message);
    this.name = 'DocumentExtractionError';
    this.code = code;
  }
}

const MAX_UPLOAD_BYTES = 10 * 1024 * 1024; // 10 MB

interface TextContentItemLike {
  str?: string;
  hasEOL?: boolean;
  transform?: number[];
  width?: number;
}

/**
 * Extracts structured plain text (preserving line breaks, headings, and bullet markers)
 * from uploaded PDF (.pdf), Word (.docx), or plain-text (.txt/.md) files.
 */
export async function extractTextFromFile(file: File): Promise<ExtractedDocument> {
  if (file.size === 0) {
    throw new DocumentExtractionError('EMPTY_FILE', `File "${file.name}" is empty.`);
  }
  if (file.size > MAX_UPLOAD_BYTES) {
    throw new DocumentExtractionError(
      'FILE_TOO_LARGE',
      `File "${file.name}" exceeds the 10 MB upload limit.`,
    );
  }

  const ext = getExtension(file.name);

  if (ext === 'txt' || ext === 'md' || file.type === 'text/plain') {
    const raw = normalizeLineEndings(await file.text());
    return finalizeResult(raw, file.name, 'text');
  }

  if (ext === 'pdf' || file.type === 'application/pdf') {
    return extractPdfText(file);
  }

  if (
    ext === 'docx' ||
    file.type === 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
  ) {
    return extractDocxText(file);
  }

  if (ext === 'doc' || file.type === 'application/msword') {
    // Check if file is actually a ZIP-based .docx renamed to .doc
    const header = new Uint8Array(await file.slice(0, 4).arrayBuffer());
    const isZip = header[0] === 0x50 && header[1] === 0x4b;
    if (isZip) {
      return extractDocxText(file);
    }
    throw new DocumentExtractionError(
      'UNSUPPORTED_LEGACY_DOC',
      'Legacy binary .doc files are not supported. Please save the document as .docx or .pdf and upload again.',
    );
  }

  throw new DocumentExtractionError(
    'UNSUPPORTED_FILE_TYPE',
    `Unsupported file format "${ext || file.type || 'unknown'}". Upload a .pdf, .docx, .txt, or .md file.`,
  );
}

async function extractPdfText(file: File): Promise<ExtractedDocument> {
  const pdfjs = await import('pdfjs-dist');
  const workerSrc = await import('pdfjs-dist/build/pdf.worker.min.mjs?url');
  pdfjs.GlobalWorkerOptions.workerSrc = workerSrc.default;

  const buffer = await file.arrayBuffer();
  const loadingTask = pdfjs.getDocument({ data: new Uint8Array(buffer) });
  const pdf = await loadingTask.promise;

  try {
    const pageTexts: string[] = [];

    for (let pageNum = 1; pageNum <= pdf.numPages; pageNum++) {
      const page = await pdf.getPage(pageNum);
      const content = await page.getTextContent();
      const lines = reconstructPdfLines(content.items as TextContentItemLike[]);
      if (lines.length > 0) {
        pageTexts.push(lines.join('\n'));
      }
    }

    const combined = normalizeBulletsAndSpacing(pageTexts.join('\n\n'));
    if (!combined) {
      throw new DocumentExtractionError(
        'NO_TEXT_IN_PDF',
        `No selectable text was found in "${file.name}". Scanned image-only PDFs require OCR first.`,
      );
    }
    return finalizeResult(combined, file.name, 'pdf', pdf.numPages);
  } finally {
    await loadingTask.destroy();
  }
}

function reconstructPdfLines(items: TextContentItemLike[]): string[] {
  const lines: string[] = [];
  let currentLine = '';
  let lastY: number | null = null;
  let lastEndX: number | null = null;

  for (const item of items) {
    const str = item.str ?? '';
    const transform = item.transform;
    const x = transform && transform.length >= 6 ? transform[4] : null;
    const y = transform && transform.length >= 6 ? transform[5] : null;

    if (lastY !== null && y !== null && Math.abs(y - lastY) > 3.5) {
      const trimmed = currentLine.trim();
      if (trimmed) {
        lines.push(trimmed);
      }
      currentLine = '';
      lastEndX = null;
    } else if (
      currentLine.length > 0 &&
      x !== null &&
      lastEndX !== null &&
      x - lastEndX > 2 &&
      !currentLine.endsWith(' ') &&
      !str.startsWith(' ')
    ) {
      currentLine += ' ';
    }

    currentLine += str;
    if (x !== null) {
      lastEndX = x + (item.width ?? 0);
    }
    if (y !== null) {
      lastY = y;
    }

    if (item.hasEOL) {
      const trimmed = currentLine.trim();
      if (trimmed) {
        lines.push(trimmed);
      }
      currentLine = '';
      lastEndX = null;
    }
  }

  const tail = currentLine.trim();
  if (tail) {
    lines.push(tail);
  }

  return lines;
}

async function extractDocxText(file: File): Promise<ExtractedDocument> {
  const mammothModule = await import('mammoth');
  const mammoth = mammothModule.default ?? mammothModule;
  const arrayBuffer = await file.arrayBuffer();

  try {
    // Convert to semantic HTML first so <li> bullet lists and headings retain line structure.
    const htmlResult = await mammoth.convertToHtml({ arrayBuffer });
    const structured = htmlToStructuredText(htmlResult.value);
    if (structured) {
      return finalizeResult(structured, file.name, 'docx');
    }

    const rawResult = await mammoth.extractRawText({ arrayBuffer });
    const fallback = normalizeBulletsAndSpacing(rawResult.value);
    if (!fallback) {
      throw new DocumentExtractionError(
        'EMPTY_DOCX',
        `No readable text was found in "${file.name}".`,
      );
    }
    return finalizeResult(fallback, file.name, 'docx');
  } catch (err) {
    if (err instanceof DocumentExtractionError) {
      throw err;
    }
    throw new DocumentExtractionError(
      'DOCX_PARSE_FAILED',
      `Could not parse "${file.name}" as a valid Word (.docx) document.`,
    );
  }
}

function htmlToStructuredText(html: string): string {
  if (!html.trim()) return '';
  const doc = new DOMParser().parseFromString(html, 'text/html');
  const lines: string[] = [];

  const walk = (node: Node) => {
    if (node.nodeType === Node.TEXT_NODE) {
      return;
    }
    if (!(node instanceof Element)) {
      node.childNodes.forEach(walk);
      return;
    }

    const tag = node.tagName.toUpperCase();
    if (tag === 'LI') {
      const text = (node.textContent ?? '').replace(/\s+/g, ' ').trim();
      if (text) {
        lines.push(`- ${text}`);
      }
      return;
    }

    if (tag === 'P' || /^H[1-6]$/.test(tag)) {
      const text = (node.textContent ?? '').replace(/\s+/g, ' ').trim();
      if (text) {
        lines.push(text);
      }
      return;
    }

    if (tag === 'TR') {
      const cells = Array.from(node.querySelectorAll('th, td'))
        .map((c) => (c.textContent ?? '').replace(/\s+/g, ' ').trim())
        .filter(Boolean);
      if (cells.length > 0) {
        lines.push(cells.join(' | '));
      }
      return;
    }

    node.childNodes.forEach(walk);
  };

  walk(doc.body);
  return normalizeBulletsAndSpacing(lines.join('\n'));
}

function normalizeLineEndings(text: string): string {
  return text.replace(/\r\n?/g, '\n').trim();
}

function normalizeBulletsAndSpacing(text: string): string {
  return normalizeLineEndings(text)
    .split('\n')
    .map((line) =>
      line
        .trim()
        // Normalize common PDF/Word bullet symbols into standard "- " bullets
        .replace(/^[•▪◦●‣–—]\s*/, '- '),
    )
    .join('\n')
    .replace(/\n{3,}/g, '\n\n')
    .trim();
}

function finalizeResult(
  text: string,
  fileName: string,
  fileType: ExtractedDocument['fileType'],
  pageCount?: number,
): ExtractedDocument {
  const cleaned = text.trim();
  if (!cleaned) {
    throw new DocumentExtractionError(
      'EMPTY_EXTRACTED_TEXT',
      `No text could be extracted from "${fileName}".`,
    );
  }
  const wordCount = cleaned.split(/\s+/).filter(Boolean).length;
  return {
    text: cleaned,
    fileName,
    fileType,
    pageCount,
    wordCount,
  };
}

function getExtension(name: string): string {
  const idx = name.lastIndexOf('.');
  if (idx < 0) return '';
  return name.slice(idx + 1).toLowerCase();
}
