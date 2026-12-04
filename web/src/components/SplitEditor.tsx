import { useId, useRef, useState, type ChangeEvent, type DragEvent, type FormEvent } from 'react';
import {
  FileText,
  Briefcase,
  RotateCcw,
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
      className="rounded-xl border border-slate-200 bg-white"
    >
      <form onSubmit={handleSubmit} noValidate>
        {/* Workspace Control Bar */}
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 bg-slate-50/70 px-5 py-3.5 rounded-t-xl">
          <div className="flex flex-wrap items-center gap-3">
            <label
              htmlFor={roleId}
              className="text-xs font-semibold tracking-wide text-slate-600 uppercase"
            >
              Target Role
            </label>
            <select
              id={roleId}
              value={role}
              onChange={(e) => void analysisStore.setRole(e.target.value as RoleProfile)}
              className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-900 focus:border-blue-600 focus:ring-2 focus:ring-blue-600/20 focus:outline-none"
            >
              {(Object.keys(ROLE_LABELS) as RoleProfile[]).map((key) => (
                <option key={key} value={key}>
                  {ROLE_LABELS[key].label}
                </option>
              ))}
            </select>
            <span className="hidden text-xs text-slate-500 xl:inline">
              Weights: {ROLE_LABELS[role].summary}
            </span>
          </div>

          <div className="flex flex-wrap items-center gap-2.5">
            <span
              className={`rounded-md border px-2.5 py-1 text-xs font-medium tabular-nums ${
                isOverLimit
                  ? 'border-red-200 bg-red-50 text-red-700'
                  : 'border-slate-200 bg-white text-slate-600'
              }`}
            >
              Payload {payloadKB} / {MAX_PAYLOAD_KB} KB
            </span>
            <button
              type="button"
              onClick={() => {
                analysisStore.clearAll();
                setTouched({ resume: false, jd: false });
              }}
              className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition-colors hover:bg-slate-100 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none"
            >
              <Trash2 className="h-3.5 w-3.5 text-slate-500" aria-hidden="true" />
              Reset
            </button>
          </div>
        </div>

        {/* Two-Column Split Editor */}
        <div className="grid grid-cols-1 divide-y divide-slate-200 lg:grid-cols-2 lg:divide-x lg:divide-y-0">
          {/* Left Pane: Candidate Resume */}
          <div
            onDragOver={(e) => {
              e.preventDefault();
              setDragTarget('resume');
            }}
            onDragLeave={() => setDragTarget((prev) => (prev === 'resume' ? null : prev))}
            onDrop={(e) => handleDrop('resume', e)}
            className={`flex flex-col gap-2.5 p-5 transition-colors ${
              dragTarget === 'resume' ? 'bg-blue-50/50' : ''
            }`}
          >
            <div className="flex flex-wrap items-center justify-between gap-2">
              <label
                htmlFor={resumeId}
                className="inline-flex items-center gap-2 text-sm font-semibold text-slate-900"
              >
                <FileText className="h-4 w-4 text-slate-600" aria-hidden="true" />
                Candidate Resume
              </label>

              <div className="flex flex-wrap items-center gap-2">
                <span className="text-xs text-slate-500 tabular-nums">{resumeWords} words</span>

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
                  className="inline-flex items-center gap-1.5 rounded-md border border-slate-300 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 transition-colors hover:bg-slate-100 disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none"
                >
                  {extractingTarget === 'resume' ? (
                    <Loader2 className="h-3.5 w-3.5 animate-spin text-blue-600" aria-hidden="true" />
                  ) : (
                    <Upload className="h-3.5 w-3.5 text-slate-500" aria-hidden="true" />
                  )}
                  {extractingTarget === 'resume' ? 'Extracting...' : 'Upload PDF / Word'}
                </button>

                <button
                  type="button"
                  onClick={() => {
                    analysisStore.loadSampleResume();
                    setTouched((prev) => ({ ...prev, resume: false }));
                  }}
                  className="inline-flex items-center gap-1 rounded-md border border-slate-200 bg-slate-100 px-2.5 py-1 text-xs font-medium text-slate-700 transition-colors hover:bg-slate-200 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none"
                >
                  Use Sample
                </button>
              </div>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-2 min-h-[20px]">
              <p id={resumeHintId} className="text-xs text-slate-500">
                Drop a <code className="text-slate-700">.pdf</code>,{' '}
                <code className="text-slate-700">.docx</code>, or{' '}
                <code className="text-slate-700">.txt</code> file, or paste plain text.
              </p>
              {uploadedFiles.resume && (
                <span className="inline-flex items-center gap-1 rounded border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[11px] font-medium text-emerald-800">
                  <FileCheck2 className="h-3 w-3" aria-hidden="true" />
                  {uploadedFiles.resume.name} ({uploadedFiles.resume.words}w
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
              placeholder="Paste your resume text here, or drop a PDF / Word (.docx) file..."
              className="w-full resize-y rounded-lg border border-slate-300 bg-slate-50/70 p-3.5 font-mono text-xs leading-relaxed text-slate-900 placeholder:text-slate-400 focus:border-blue-600 focus:bg-white focus:ring-2 focus:ring-blue-600/15 focus:outline-none"
            />
            {resumeTooShort && (
              <p className="flex items-center gap-1.5 text-xs text-red-600" role="alert">
                <AlertCircle className="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                Enter or upload at least 5 words of resume text.
              </p>
            )}
          </div>

          {/* Right Pane: Target Job Description */}
          <div
            onDragOver={(e) => {
              e.preventDefault();
              setDragTarget('jd');
            }}
            onDragLeave={() => setDragTarget((prev) => (prev === 'jd' ? null : prev))}
            onDrop={(e) => handleDrop('jd', e)}
            className={`flex flex-col gap-2.5 p-5 transition-colors ${
              dragTarget === 'jd' ? 'bg-blue-50/50' : ''
            }`}
          >
            <div className="flex flex-wrap items-center justify-between gap-2">
              <label
                htmlFor={jdId}
                className="inline-flex items-center gap-2 text-sm font-semibold text-slate-900"
              >
                <Briefcase className="h-4 w-4 text-slate-600" aria-hidden="true" />
                Target Job Description
              </label>

              <div className="flex flex-wrap items-center gap-2">
                <span className="text-xs text-slate-500 tabular-nums">{jdWords} words</span>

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
                  className="inline-flex items-center gap-1.5 rounded-md border border-slate-300 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 transition-colors hover:bg-slate-100 disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none"
                >
                  {extractingTarget === 'jd' ? (
                    <Loader2 className="h-3.5 w-3.5 animate-spin text-blue-600" aria-hidden="true" />
                  ) : (
                    <Upload className="h-3.5 w-3.5 text-slate-500" aria-hidden="true" />
                  )}
                  {extractingTarget === 'jd' ? 'Extracting...' : 'Upload PDF / Word'}
                </button>

                <button
                  type="button"
                  onClick={() => {
                    analysisStore.loadSampleJD();
                    setTouched((prev) => ({ ...prev, jd: false }));
                  }}
                  title="Restore default job description for selected role"
                  className="inline-flex items-center gap-1 rounded-md border border-slate-200 bg-slate-100 px-2.5 py-1 text-xs font-medium text-slate-700 transition-colors hover:bg-slate-200 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none"
                >
                  <RotateCcw className="h-3 w-3 text-slate-500" aria-hidden="true" />
                  Default JD
                </button>
              </div>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-2 min-h-[20px]">
              <p id={jdHintId} className="text-xs text-slate-500">
                Pre-filled for <span className="font-medium text-slate-700">{ROLE_LABELS[role].label}</span>, or upload/paste a custom posting.
              </p>
              {uploadedFiles.jd && (
                <span className="inline-flex items-center gap-1 rounded border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[11px] font-medium text-emerald-800">
                  <FileCheck2 className="h-3 w-3" aria-hidden="true" />
                  {uploadedFiles.jd.name} ({uploadedFiles.jd.words}w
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
              placeholder="Paste the target job description or drop a PDF / Word (.docx) file..."
              className="w-full resize-y rounded-lg border border-slate-300 bg-slate-50/70 p-3.5 font-mono text-xs leading-relaxed text-slate-900 placeholder:text-slate-400 focus:border-blue-600 focus:bg-white focus:ring-2 focus:ring-blue-600/15 focus:outline-none"
            />
            {jdTooShort && (
              <p className="flex items-center gap-1.5 text-xs text-red-600" role="alert">
                <AlertCircle className="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
                Enter or upload at least 5 words of job description text.
              </p>
            )}
          </div>
        </div>

        {/* Footer Action Bar & Error Banner */}
        <div className="space-y-3 border-t border-slate-200 bg-slate-50/70 px-5 py-3.5 rounded-b-xl">
          {error && (
            <div
              role="alert"
              className="flex items-start gap-2.5 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-800"
            >
              <AlertCircle className="mt-0.5 h-4 w-4 shrink-0 text-red-600" aria-hidden="true" />
              <div>
                <p className="font-semibold">
                  [{error.code}] {error.message}
                </p>
                {error.details && <p className="mt-0.5 text-xs text-red-700">{error.details}</p>}
              </div>
            </div>
          )}

          <div className="flex flex-wrap items-center justify-between gap-3">
            <button
              type="button"
              onClick={() => {
                analysisStore.loadSampleResume();
                analysisStore.loadSampleJD();
                setTouched({ resume: false, jd: false });
              }}
              className="text-xs font-medium text-blue-700 underline decoration-blue-300 underline-offset-4 transition-colors hover:text-blue-900"
            >
              Load sample resume &amp; JD for {ROLE_LABELS[role].label}
            </button>

            <button
              type="submit"
              disabled={isLoading || extractingTarget !== null || isOverLimit}
              className="inline-flex items-center gap-2 rounded-lg bg-slate-900 px-5 py-2 text-sm font-semibold text-white transition-colors hover:bg-slate-800 disabled:cursor-not-allowed disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:ring-offset-2 focus-visible:outline-none"
            >
              {isLoading ? (
                <>
                  <Loader2 className="h-4 w-4 animate-spin" aria-hidden="true" />
                  Analyzing...
                </>
              ) : (
                <>
                  <Play className="h-4 w-4" aria-hidden="true" />
                  Analyze ATS Match
                </>
              )}
            </button>
          </div>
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
