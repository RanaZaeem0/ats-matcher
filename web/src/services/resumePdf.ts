const PAGE_MARGIN = 48;
const BODY_FONT_SIZE = 10;
const LINE_HEIGHT = 14.5;

const HEADING_RE =
  /^(SUMMARY|PROFESSIONAL SUMMARY|EXPERIENCE|WORK EXPERIENCE|PROFESSIONAL EXPERIENCE|SKILLS|TECHNICAL SKILLS|CORE SKILLS|EDUCATION|CERTIFICATIONS|PROJECTS|ACHIEVEMENTS|AWARDS|PUBLICATIONS|LANGUAGES|VOLUNTEER|INTERESTS)\s*:?$/i;
const BULLET_RE = /^\s*[-*•·]\s+/;

interface Segment {
  text: string;
  kind: 'heading' | 'bullet' | 'body' | 'contact' | 'gap';
}

function classify(line: string): Segment {
  const trimmed = line.trim();
  if (!trimmed) {
    return { text: '', kind: 'gap' };
  }
  if (HEADING_RE.test(trimmed)) {
    return { text: trimmed.replace(/:$/, ''), kind: 'heading' };
  }
  if (BULLET_RE.test(trimmed)) {
    return { text: trimmed.replace(BULLET_RE, ''), kind: 'bullet' };
  }
  // A contact line: contains an address, separator, or URL.
  if (trimmed.includes('@') || trimmed.includes('|') || /https?:\/\//.test(trimmed)) {
    return { text: trimmed, kind: 'contact' };
  }
  return { text: trimmed, kind: 'body' };
}

/**
 * Renders plain-text resume content into a selectable-text PDF (no images), which
 * keeps it parseable by ATS software. jspdf is imported lazily so it stays out of
 * the initial bundle.
 */
export async function downloadResumePdf(resumeText: string, filename: string): Promise<void> {
  const { jsPDF } = await import('jspdf');

  const doc = new jsPDF({ unit: 'pt', format: 'a4', compress: true });
  const pageWidth = doc.internal.pageSize.getWidth();
  const pageHeight = doc.internal.pageSize.getHeight();
  const contentWidth = pageWidth - PAGE_MARGIN * 2;

  let y = PAGE_MARGIN;

  const ensureSpace = (needed: number) => {
    if (y + needed > pageHeight - PAGE_MARGIN) {
      doc.addPage();
      y = PAGE_MARGIN;
    }
  };

  const writeWrapped = (
    text: string,
    indent: number,
    fontSize: number,
    style: 'normal' | 'bold' | 'italic',
  ) => {
    doc.setFont('helvetica', style);
    doc.setFontSize(fontSize);
    const lines = doc.splitTextToSize(text, contentWidth - indent) as string[];
    for (const line of lines) {
      ensureSpace(LINE_HEIGHT);
      doc.text(line, PAGE_MARGIN + indent, y);
      y += LINE_HEIGHT;
    }
  };

  // First non-empty line is usually the candidate name: render it larger.
  let nameRendered = false;

  for (const raw of resumeText.replace(/\r\n/g, '\n').split('\n')) {
    const seg = classify(raw);

    if (seg.kind === 'gap') {
      y += 4;
      continue;
    }

    if (seg.kind === 'heading') {
      y += 6;
      ensureSpace(LINE_HEIGHT + 6);
      doc.setFont('helvetica', 'bold');
      doc.setFontSize(BODY_FONT_SIZE + 1.5);
      doc.setTextColor(17, 24, 39);
      doc.text(seg.text.toUpperCase(), PAGE_MARGIN, y);
      y += 4;
      doc.setDrawColor(203, 213, 225);
      doc.setLineWidth(0.7);
      doc.line(PAGE_MARGIN, y, pageWidth - PAGE_MARGIN, y);
      y += LINE_HEIGHT - 2;
      doc.setTextColor(0, 0, 0);
      continue;
    }

    if (!nameRendered) {
      nameRendered = true;
      doc.setFont('helvetica', 'bold');
      doc.setFontSize(BODY_FONT_SIZE + 7);
      doc.setTextColor(17, 24, 39);
      const nameLines = doc.splitTextToSize(seg.text, contentWidth) as string[];
      for (const line of nameLines) {
        ensureSpace(LINE_HEIGHT + 6);
        doc.text(line, PAGE_MARGIN, y);
        y += LINE_HEIGHT + 6;
      }
      doc.setTextColor(0, 0, 0);
      continue;
    }

    if (seg.kind === 'bullet') {
      ensureSpace(LINE_HEIGHT);
      doc.setFont('helvetica', 'normal');
      doc.setFontSize(BODY_FONT_SIZE);
      doc.text('•', PAGE_MARGIN + 2, y);
      writeWrapped(seg.text, 16, BODY_FONT_SIZE, 'normal');
      continue;
    }

    if (seg.kind === 'contact') {
      writeWrapped(seg.text, 0, BODY_FONT_SIZE - 0.5, 'normal');
      continue;
    }

    writeWrapped(seg.text, 0, BODY_FONT_SIZE, 'normal');
  }

  doc.save(filename);
}
