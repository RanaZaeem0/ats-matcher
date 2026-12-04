import { useId, useRef, useState, type ChangeEvent, type DragEvent, type FormEvent } from 'react';
import {
  FileText,
  Briefcase,
  Sparkles,
  Trash2,
  Play,
  Loader2,
  AlertCircle,
  Upload,
  FileCheck2,
} from 'lucide-react';
import { analysisStore, useAnalysisStore } from '../store/useAnalysisStore';
import { ROLE_LABELS } from '../data/samples';
import type { RoleProfile } from '../types/ats';

const MAX_PAYLOAD_KB = 50;
const ACCEPTED_FILE_TYPES = '.pdf,.docx,.doc,.txt,.md';

function countWords(text: string): number {
  const trimmed = text.trim();
  if (!trimmed) return 0;
  return trimmed.split(/\s+/).length;
}

export function SplitEditor() {
  const {
    resumeText,
    jobDescription,
    role,
    isLoading,
    extractingTarget,
    uploadedFiles,
    error,
  } = useAnalysisStore();

  const [touched, setTouched] = useState<{ resume: boolean; jd: boolean }>({
    resume: false,
    jd: false,
  });
  const [dragTarget, setDragTarget] = useState<'resume' | 'jd' | null>(null);

  const resumeFileInputRef = useRef<HTMLInputElement>(null);
  const jdFileInputRef = useRef<HTMLInputElement>(null);

  const resumeId = useId();
  const resumeHintId = useId();
  const jdId = useId();
  const jdHintId = useId();
  const roleId = useId();

  const resumeWords = countWords(resumeText);
  const jdWords = countWords(jobDescription);
  const payloadBytes = new Blob([
    JSON.stringify({ resumeText, jobDescription, role }),
  ]).size;
  const payloadKB = (payloadBytes / 1024).toFixed(1);
  const isOverLimit = payloadBytes > MAX_PAYLOAD_KB * 1024;

  const resumeTooShort = touched.resume && resumeWords < 5;
  const jdTooShort = touched.jd && jdWords < 5;

  const handleFileChange = (target: 'resume' | 'jd', e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file) return;
    setTouched((prev) => ({ ...prev, [target]: false }));
    void analysisStore.uploadDocument(target, file);
  };

  const handleDrop = (target: 'resume' | 'jd', e: DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    setDragTarget(null);
    const file = e.dataTransfer.files?.[0];
    if (!file) return;
    setTouched((prev) => ({ ...prev, [target]: false }));
    void analysisStore.uploadDocument(target, file);
  };

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    setTouched({ resume: true, jd: true });
    if (resumeWords < 5 || jdWords < 5 || isOverLimit) {
      return;
    }
    void analysisStore.runAnalysis();
  };

  return (
    <section
      aria-label="Resume and Job Description Workspace"
      className="rounded-2xl border border-slate-800 bg-slate-900/70 p-5 shadow-xl backdrop-blur"
    >
      <form onSubmit={handleSubmit} noValidate className="space-y-4">
        {/* Top Controls Bar */}
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-800 pb-4">
          <div className="flex flex-wrap items-center gap-3">
            <label
              htmlFor={roleId}
              className="text-xs font-semibold tracking-wider text-slate-400 uppercase"
            >
              Target Role Profile
            </label>
            <select
              id={roleId}
              value={role}
              onChange={(e) => void analysisStore.setRole(e.target.value as RoleProfile)}
              className="rounded-lg border border-slate-700 bg-slate-950 px-3 py-1.5 text-sm font-medium text-slate-100 focus:border-indigo-500 focus:ring-2 focus:ring-indigo-500/30 focus:outline-none"
            >
              {(Object.keys(ROLE_LABELS) as RoleProfile[]).map((key) => (
                <option key={key} value={key}>
                  {ROLE_LABELS[key].label}
                </option>
              ))}
            </select>
            <span className="hidden text-xs text-slate-400 xl:inline">
              {ROLE_LABELS[role].summary}
            </span>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <span
              className={`rounded-md px-2.5 py-1 text-xs font-medium ${
                isOverLimit
                  ? 'bg-rose-500/15 text-rose-300 ring-1 ring-rose-500/40'
                  : 'bg-slate-800 text-slate-300'
              }`}
            >
              Payload: {payloadKB} / {MAX_PAYLOAD_KB} KB
            </span>
            <button
              type="button"
              onClick={() => {
                analysisStore.clearAll();
                setTouched({ resume: false, jd: false });
              }}
              className="inline-flex items-center gap-1.5 rounded-lg border border-slate-700 bg-slate-950 px-3 py-1.5 text-xs font-medium text-slate-300 transition hover:border-slate-600 hover:text-white focus-visible:ring-2 focus-visible:ring-indigo-500 focus-visible:outline-none"
            >
              <Trash2 className="h-3.5 w-3.5" aria-hidden="true" />
              Clear
            </button>
          </div>
        </div>

        {/* Side-by-Side Split Editors */}
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
          {/* Left Pane: Resume */}
          <div
            onDragOver={(e) => {
              e.preventDefault();
              setDragTarget('resume');
            }}
            onDragLeave={() => setDragTarget((prev) => (prev === 'resume' ? null : prev))}
            onDrop={(e) => handleDrop('resume', e)}
            className={`flex flex-col gap-2 rounded-xl transition ${
              dragTarget === 'resume' ? 'ring-2 ring-indigo-400 ring-offset-2 ring-offset-slate-900' : ''
            }`}
          >
            <div className="flex flex-wrap items-center justify-between gap-2">
              <label
                htmlFor={resumeId}
                className="inline-flex items-center gap-2 text-sm font-semibold text-slate-200"
              >
                <FileText className="h-4 w-4 text-indigo-400" aria-hidden="true" />
                Resume Text
              </label>
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-xs text-slate-400">{resumeWords} words</span>

                <input
                  ref={resumeFileInputRef}
                  type="file"
                  accept={ACCEPTED_FILE_TYPES}
                  onChange={(e) => handleFileChange('resume', e)}
                  className="visually-hidden"
                  aria-label="Upload resume PDF or Word file"
                />
                <button
                  type="button"
                  disabled={extractingTarget !== null}
                  onClick={() => resumeFileInputRef.current?.click()}
                  className="inline-flex items-center gap-1.5 rounded-md border border-sky-500/30 bg-sky-500/10 px-2.5 py-1 text-xs font-medium text-sky-200 transition hover:bg-sky-500/20 disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-sky-400 focus-visible:outline-none"
                >
                  {extractingTarget === 'resume' ? (
                    <Loader2 className="h-3 w-3 animate-spin" aria-hidden="true" />
                  ) : (
                    <Upload className="h-3 w-3" aria-hidden="true" />
                  )}
                  {extractingTarget === 'resume' ? 'Extracting...' : 'Upload PDF / Word'}
                </button>

                <button
                  type="button"
                  onClick={() => {
                    analysisStore.loadSampleResume();
                    setTouched((prev) => ({ ...prev, resume: false }));
                  }}
                  className="inline-flex items-center gap-1 rounded-md border border-indigo-500/30 bg-indigo-500/10 px-2.5 py-1 text-xs font-medium text-indigo-300 transition hover:bg-indigo-500/20 focus-visible:ring-2 focus-visible:ring-indigo-400 focus-visible:outline-none"
                >
                  <Sparkles className="h-3 w-3" aria-hidden="true" />
                  Load Sample
                </button>
              </div>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-2">
              <p id={resumeHintId} className="text-xs text-slate-400">
                Upload or drop <code className="text-slate-300">.pdf</code>,{' '}
                <code className="text-slate-300">.docx</code>, or{' '}
                <code className="text-slate-300">.txt</code> — or paste text directly.
              </p>
              {uploadedFiles.resume && (
                <span className="inline-flex items-center gap-1 rounded-md border border-emerald-500/30 bg-emerald-500/10 px-2 py-0.5 text-[11px] font-medium text-emerald-200">
                  <FileCheck2 className="h-3 w-3" aria-hidden="true" />
                  {uploadedFiles.resume.name} ({uploadedFiles.resume.words} words
                  {uploadedFiles.resume.pages ? `, ${uploadedFiles.resume.pages}p` : ''})
                </span>
              )}
            </div>

            <textarea
              id={resumeId}
              value={resumeText}
              onChange={(e) => analysisStore.setResumeText(e.target.value)}
              onBlur={() => setTouched((prev) => ({ ...prev, resume: true }))}
              required
              minLength={10}
              rows={13}
              aria-describedby={resumeHintId}
              aria-invalid={resumeTooShort}
              placeholder="Paste your plain-text resume or drag & drop a PDF / Word (.docx) file here..."
              className="w-full resize-y rounded-xl border border-slate-700 bg-slate-950/90 p-3.5 font-mono text-xs leading-relaxed text-slate-100 placeholder:text-slate-600 focus:border-indigo-500 focus:ring-2 focus:ring-indigo-500/25 focus:outline-none"
            />
            {resumeTooShort && (
              <p className="flex items-center gap-1.5 text-xs text-rose-400" role="alert">
                <AlertCircle className="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                Error: Paste or upload at least 5 words of resume text.
              </p>
            )}
          </div>

          {/* Right Pane: Job Description */}
          <div
            onDragOver={(e) => {
              e.preventDefault();
              setDragTarget('jd');
            }}
            onDragLeave={() => setDragTarget((prev) => (prev === 'jd' ? null : prev))}
            onDrop={(e) => handleDrop('jd', e)}
            className={`flex flex-col gap-2 rounded-xl transition ${
              dragTarget === 'jd' ? 'ring-2 ring-emerald-400 ring-offset-2 ring-offset-slate-900' : ''
            }`}
          >
            <div className="flex flex-wrap items-center justify-between gap-2">
              <label
                htmlFor={jdId}
                className="inline-flex items-center gap-2 text-sm font-semibold text-slate-200"
              >
                <Briefcase className="h-4 w-4 text-emerald-400" aria-hidden="true" />
                Target Job Description
              </label>
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-xs text-slate-400">{jdWords} words</span>

                <input
                  ref={jdFileInputRef}
                  type="file"
                  accept={ACCEPTED_FILE_TYPES}
                  onChange={(e) => handleFileChange('jd', e)}
                  className="visually-hidden"
                  aria-label="Upload job description PDF or Word file"
                />
                <button
                  type="button"
                  disabled={extractingTarget !== null}
                  onClick={() => jdFileInputRef.current?.click()}
                  className="inline-flex items-center gap-1.5 rounded-md border border-sky-500/30 bg-sky-500/10 px-2.5 py-1 text-xs font-medium text-sky-200 transition hover:bg-sky-500/20 disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-sky-400 focus-visible:outline-none"
                >
                  {extractingTarget === 'jd' ? (
                    <Loader2 className="h-3 w-3 animate-spin" aria-hidden="true" />
                  ) : (
                    <Upload className="h-3 w-3" aria-hidden="true" />
                  )}
                  {extractingTarget === 'jd' ? 'Extracting...' : 'Upload PDF / Word'}
                </button>

                <button
                  type="button"
                  onClick={() => {
                    analysisStore.loadSampleJD();
                    setTouched((prev) => ({ ...prev, jd: false }));
                  }}
                  className="inline-flex items-center gap-1 rounded-md border border-emerald-500/30 bg-emerald-500/10 px-2.5 py-1 text-xs font-medium text-emerald-300 transition hover:bg-emerald-500/20 focus-visible:ring-2 focus-visible:ring-emerald-400 focus-visible:outline-none"
                >
                  <Sparkles className="h-3 w-3" aria-hidden="true" />
                  Load Sample
                </button>
              </div>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-2">
              <p id={jdHintId} className="text-xs text-slate-400">
                Upload or drop <code className="text-slate-300">.pdf</code>,{' '}
                <code className="text-slate-300">.docx</code>, or{' '}
                <code className="text-slate-300">.txt</code> — auto-analyzes once both panes are ready.
              </p>
              {uploadedFiles.jd && (
                <span className="inline-flex items-center gap-1 rounded-md border border-emerald-500/30 bg-emerald-500/10 px-2 py-0.5 text-[11px] font-medium text-emerald-200">
                  <FileCheck2 className="h-3 w-3" aria-hidden="true" />
                  {uploadedFiles.jd.name} ({uploadedFiles.jd.words} words
                  {uploadedFiles.jd.pages ? `, ${uploadedFiles.jd.pages}p` : ''})
                </span>
              )}
            </div>

            <textarea
              id={jdId}
              value={jobDescription}
              onChange={(e) => analysisStore.setJobDescription(e.target.value)}
              onBlur={() => setTouched((prev) => ({ ...prev, jd: true }))}
              required
              minLength={10}
              rows={13}
              aria-describedby={jdHintId}
              aria-invalid={jdTooShort}
              placeholder="Paste the target job description or drag & drop a PDF / Word (.docx) file here..."
              className="w-full resize-y rounded-xl border border-slate-700 bg-slate-950/90 p-3.5 font-mono text-xs leading-relaxed text-slate-100 placeholder:text-slate-600 focus:border-emerald-500 focus:ring-2 focus:ring-emerald-500/25 focus:outline-none"
            />
            {jdTooShort && (
              <p className="flex items-center gap-1.5 text-xs text-rose-400" role="alert">
                <AlertCircle className="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                Error: Paste or upload at least 5 words of job description text.
              </p>
            )}
          </div>
        </div>

        {/* Server or Extraction Error Banner */}
        {error && (
          <div
            role="alert"
            className="flex items-start gap-2.5 rounded-xl border border-rose-500/40 bg-rose-500/10 p-3.5 text-sm text-rose-200"
          >
            <AlertCircle className="mt-0.5 h-4 w-4 shrink-0 text-rose-400" aria-hidden="true" />
            <div>
              <p className="font-semibold">
                [{error.code}] {error.message}
              </p>
              {error.details && <p className="mt-0.5 text-xs text-rose-300/90">{error.details}</p>}
            </div>
          </div>
        )}

        {/* Submit Row */}
        <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
          <div className="flex flex-wrap items-center gap-2 text-xs text-slate-400">
            <button
              type="button"
              onClick={() => {
                analysisStore.loadSampleResume();
                analysisStore.loadSampleJD();
                setTouched({ resume: false, jd: false });
              }}
              className="underline decoration-slate-600 underline-offset-4 transition hover:text-slate-200"
            >
              Load both samples for {ROLE_LABELS[role].label}
            </button>
          </div>

          <button
            type="submit"
            disabled={isLoading || extractingTarget !== null || isOverLimit}
            className="inline-flex items-center gap-2 rounded-xl bg-indigo-600 px-5 py-2.5 text-sm font-semibold text-white shadow-lg shadow-indigo-600/25 transition hover:bg-indigo-500 disabled:cursor-not-allowed disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-indigo-400 focus-visible:ring-offset-2 focus-visible:ring-offset-slate-900 focus-visible:outline-none"
          >
            {isLoading ? (
              <>
                <Loader2 className="h-4 w-4 animate-spin" aria-hidden="true" />
                Running Concurrent Go Rules...
              </>
            ) : (
              <>
                <Play className="h-4 w-4" aria-hidden="true" />
                Analyze ATS Match
              </>
            )}
          </button>
        </div>

        <div className="visually-hidden" role="status" aria-live="polite">
          {extractingTarget
            ? `Extracting text from uploaded ${extractingTarget} file.`
            : isLoading
              ? 'Running concurrent ATS analysis.'
              : ''}
        </div>
      </form>
    </section>
  );
}
