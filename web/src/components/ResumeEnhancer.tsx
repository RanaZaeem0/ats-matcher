import { useState } from 'react';
import {
  Sparkles,
  Loader2,
  ArrowRight,
  CheckCircle2,
  AlertTriangle,
  ChevronDown,
  ChevronUp,
  RotateCcw,
  X,
  Cpu,
  Target,
  Download,
  FileText,
  FileDown,
  Check,
} from 'lucide-react';
import { analysisStore, useAnalysisStore } from '../store/useAnalysisStore';
import { downloadResumePdf } from '../services/resumePdf';

function scoreTone(score: number): string {
  if (score >= 85) return 'text-emerald-700';
  if (score >= 70) return 'text-blue-700';
  if (score >= 55) return 'text-amber-700';
  return 'text-red-700';
}

function downloadText(filename: string, content: string, mimeType: string) {
  const blob = new Blob([content], { type: mimeType });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}

function downloadMarkdown(markdown: string, filename: string) {
  downloadText(filename, markdown, 'text/markdown;charset=utf-8');
}

export function ResumeEnhancer() {
  const { report, enhanceResult, isEnhancing, error, role } = useAnalysisStore();
  const [showDraft, setShowDraft] = useState(false);
  const [pdfState, setPdfState] = useState<'idle' | 'working' | 'done'>('idle');

  if (!report) {
    return null;
  }

  const rewriteError =
    error && (error.code.startsWith('LLM_') || error.code.startsWith('ENHANCE_')) ? error : null;

  // Once a result exists, drive the panel from it; otherwise offer the action.
  if (!enhanceResult) {
    return (
      <section
        aria-label="AI Resume Rewrite"
        className="rounded-xl border border-slate-200 bg-white p-6"
      >
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div className="max-w-2xl">
            <h2 className="flex items-center gap-2 text-sm font-semibold text-slate-900">
              <Sparkles className="h-4.5 w-4.5 text-blue-600" aria-hidden="true" />
              Rewrite Resume for This Job
            </h2>
            <p className="mt-1 text-xs leading-relaxed text-slate-600">
              Current match is{' '}
              <span className="font-semibold text-slate-900">
                {report.overallScore.toFixed(1)} / 100
              </span>
              . The rewrite loop targets the missing hard skills and keywords below, then re-scores each
              draft and keeps the best one that does not invent experience.
            </p>
            {(report.missingSkills.length > 0 || report.missingKeywords.length > 0) && (
              <div className="mt-3 flex flex-wrap gap-1.5">
                {report.missingSkills.map((skill) => (
                  <span
                    key={`s-${skill}`}
                    className="rounded border border-red-200 bg-red-50 px-2 py-0.5 text-[11px] font-medium text-red-800"
                  >
                    {skill}
                  </span>
                ))}
                {report.missingKeywords.slice(0, 10).map((kw) => (
                  <span
                    key={`k-${kw}`}
                    className="rounded border border-amber-200 bg-amber-50 px-2 py-0.5 text-[11px] font-medium text-amber-800"
                  >
                    {kw}
                  </span>
                ))}
              </div>
            )}
            {rewriteError && (
              <div
                role="alert"
                className="mt-3 flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 p-2.5 text-xs text-red-800"
              >
                <AlertTriangle className="mt-0.5 h-3.5 w-3.5 shrink-0 text-red-600" aria-hidden="true" />
                <div>
                  <p className="font-semibold">
                    [{rewriteError.code}] {rewriteError.message}
                  </p>
                  {rewriteError.details && (
                    <p className="mt-0.5 leading-relaxed text-red-700">{rewriteError.details}</p>
                  )}
                </div>
              </div>
            )}
          </div>

          <button
            type="button"
            disabled={isEnhancing}
            onClick={() => void analysisStore.enhanceResume()}
            className="inline-flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-semibold text-white transition-colors hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-60 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:ring-offset-2 focus-visible:outline-none"
          >
            {isEnhancing ? (
              <>
                <Loader2 className="h-4 w-4 animate-spin" aria-hidden="true" />
                Rewriting &amp; re-scoring...
              </>
            ) : (
              <>
                <Sparkles className="h-4 w-4" aria-hidden="true" />
                Rewrite to boost score
              </>
            )}
          </button>
        </div>
      </section>
    );
  }

  const { originalScore, bestScore, improved, targetReached, targetScore, attempts, model, provider } =
    enhanceResult;
  const delta = bestScore - originalScore;

  return (
    <section
      aria-label="AI Resume Rewrite Result"
      className="rounded-xl border border-slate-200 bg-white p-6"
    >
      <div className="flex flex-wrap items-start justify-between gap-4 border-b border-slate-200 pb-4">
        <div>
          <h2 className="flex items-center gap-2 text-sm font-semibold text-slate-900">
            <Sparkles className="h-4.5 w-4.5 text-blue-600" aria-hidden="true" />
            Rewrite Result
          </h2>
          <p className="mt-0.5 flex flex-wrap items-center gap-2 text-xs text-slate-500">
            <span className="inline-flex items-center gap-1">
              <Cpu className="h-3.5 w-3.5" aria-hidden="true" />
              {provider} · {model}
            </span>
            <span aria-hidden="true">•</span>
            <span>{attempts.length} draft(s) scored</span>
            <span aria-hidden="true">•</span>
            <span className="inline-flex items-center gap-1">
              <Target className="h-3.5 w-3.5" aria-hidden="true" />
              target {targetScore.toFixed(0)}
            </span>
          </p>
        </div>

        <button
          type="button"
          onClick={() => analysisStore.dismissEnhance()}
          aria-label="Dismiss rewrite result"
          className="inline-flex items-center gap-1 rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs font-medium text-slate-600 transition-colors hover:bg-slate-100 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none"
        >
          <X className="h-3.5 w-3.5" aria-hidden="true" />
          Dismiss
        </button>
      </div>

      {/* Score delta */}
      <div className="mt-4 flex flex-wrap items-center gap-4">
        <div className="flex items-baseline gap-2 tabular-nums">
          <span className={`text-2xl font-bold ${scoreTone(originalScore)}`}>
            {originalScore.toFixed(1)}
          </span>
          <ArrowRight className="h-4 w-4 text-slate-400" aria-hidden="true" />
          <span className={`text-2xl font-bold ${scoreTone(bestScore)}`}>{bestScore.toFixed(1)}</span>
          <span className="text-xs text-slate-500">/ 100</span>
        </div>

        {improved ? (
          <span className="inline-flex items-center gap-1 rounded border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-xs font-semibold text-emerald-800">
            <CheckCircle2 className="h-3.5 w-3.5" aria-hidden="true" />+{delta.toFixed(1)} points
          </span>
        ) : (
          <span className="inline-flex items-center gap-1 rounded border border-amber-200 bg-amber-50 px-2 py-0.5 text-xs font-semibold text-amber-800">
            <AlertTriangle className="h-3.5 w-3.5" aria-hidden="true" />
            No higher-scoring rewrite found
          </span>
        )}

        {targetReached && (
          <span className="inline-flex items-center gap-1 rounded border border-blue-200 bg-blue-50 px-2 py-0.5 text-xs font-semibold text-blue-800">
            Target reached
          </span>
        )}
      </div>

      {/* Per-iteration scores */}
      {attempts.length > 0 && (
        <div className="mt-4 overflow-hidden rounded-lg border border-slate-200">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-50 text-slate-600">
              <tr>
                <th className="px-3 py-2 font-semibold">Draft</th>
                <th className="px-3 py-2 font-semibold">Score</th>
                <th className="px-3 py-2 font-semibold">Grade</th>
                <th className="px-3 py-2 font-semibold">Adopted</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {attempts.map((attempt) => (
                <tr key={attempt.iteration} className={attempt.applied ? 'bg-emerald-50/50' : ''}>
                  <td className="px-3 py-2 tabular-nums">#{attempt.iteration}</td>
                  <td className={`px-3 py-2 font-semibold tabular-nums ${scoreTone(attempt.overallScore)}`}>
                    {attempt.overallScore.toFixed(1)}
                  </td>
                  <td className="px-3 py-2 text-slate-600">{attempt.grade}</td>
                  <td className="px-3 py-2">
                    {attempt.applied ? (
                      <span className="inline-flex items-center gap-1 font-medium text-emerald-700">
                        <CheckCircle2 className="h-3.5 w-3.5" aria-hidden="true" />
                        Yes
                      </span>
                    ) : (
                      <span className="text-slate-400">—</span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Remaining gaps */}
      {(enhanceResult.remainingSkills.length > 0 || enhanceResult.remainingKeywords.length > 0) && (
        <div className="mt-4 rounded-lg border border-amber-200 bg-amber-50/60 p-3.5">
          <p className="text-xs font-semibold text-amber-900">Still missing after rewrite</p>
          <div className="mt-2 flex flex-wrap gap-1.5">
            {enhanceResult.remainingSkills.map((skill) => (
              <span
                key={`rs-${skill}`}
                className="rounded border border-red-200 bg-white px-2 py-0.5 text-[11px] font-medium text-red-800"
              >
                {skill}
              </span>
            ))}
            {enhanceResult.remainingKeywords.map((kw) => (
              <span
                key={`rk-${kw}`}
                className="rounded border border-amber-200 bg-white px-2 py-0.5 text-[11px] font-medium text-amber-800"
              >
                {kw}
              </span>
            ))}
          </div>
          <p className="mt-2 text-[11px] leading-relaxed text-amber-800">
            These terms were not evidenced in your resume. Add them only if you can back them up —
            the rewrite deliberately avoids inventing experience.
          </p>
        </div>
      )}

      {/* Draft preview + adopt + download */}
      <div className="mt-4 flex flex-wrap items-center gap-2">
        <button
          type="button"
          onClick={() => setShowDraft((prev) => !prev)}
          className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition-colors hover:bg-slate-100 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none"
        >
          {showDraft ? (
            <ChevronUp className="h-3.5 w-3.5" aria-hidden="true" />
          ) : (
            <ChevronDown className="h-3.5 w-3.5" aria-hidden="true" />
          )}
          {showDraft ? 'Hide rewritten resume' : 'Preview rewritten resume'}
        </button>

        <button
          type="button"
          disabled={!improved || isEnhancing}
          onClick={() => void analysisStore.adoptRewrite()}
          className="inline-flex items-center gap-1.5 rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white transition-colors hover:bg-slate-800 disabled:cursor-not-allowed disabled:opacity-50 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none"
        >
          <RotateCcw className="h-3.5 w-3.5" aria-hidden="true" />
          Use rewritten resume
        </button>
      </div>

      {/* Export the improved resume */}
      <div className="mt-3 rounded-lg border border-slate-200 bg-slate-50/70 p-3.5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <p className="text-xs font-semibold text-slate-900">Download the improved resume</p>
            <p className="mt-0.5 text-[11px] text-slate-500">
              PDF keeps selectable text so ATS parsers can read it.
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={() => {
                setPdfState('working');
                downloadResumePdf(
                  enhanceResult.rewrittenResume,
                  `ats-resume-${role.toLowerCase()}.pdf`,
                )
                  .then(() => {
                    setPdfState('done');
                    window.setTimeout(() => setPdfState('idle'), 2000);
                  })
                  .catch(() => setPdfState('idle'));
              }}
              className="inline-flex items-center gap-1.5 rounded-lg bg-blue-600 px-3 py-1.5 text-xs font-semibold text-white transition-colors hover:bg-blue-700 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:ring-offset-2 focus-visible:outline-none"
            >
              {pdfState === 'working' ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" aria-hidden="true" />
              ) : pdfState === 'done' ? (
                <Check className="h-3.5 w-3.5" aria-hidden="true" />
              ) : (
                <FileDown className="h-3.5 w-3.5" aria-hidden="true" />
              )}
              {pdfState === 'done' ? 'Downloaded' : 'Download PDF'}
            </button>

            <button
              type="button"
              onClick={() =>
                downloadText(
                  `ats-resume-${role.toLowerCase()}.txt`,
                  enhanceResult.rewrittenResume,
                  'text/plain;charset=utf-8',
                )
              }
              className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition-colors hover:bg-slate-100 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none"
            >
              <FileText className="h-3.5 w-3.5 text-slate-500" aria-hidden="true" />
              .txt
            </button>

            <button
              type="button"
              onClick={() =>
                downloadMarkdown(
                  `# Rewritten Resume\n\n${enhanceResult.rewrittenResume}\n`,
                  `ats-resume-${role.toLowerCase()}.md`,
                )
              }
              className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition-colors hover:bg-slate-100 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none"
            >
              <Download className="h-3.5 w-3.5 text-slate-500" aria-hidden="true" />
              .md
            </button>
          </div>
        </div>
      </div>

      {showDraft && (
        <pre className="mt-3 max-h-80 overflow-auto rounded-lg border border-slate-200 bg-slate-50 p-3.5 font-mono text-[11px] leading-relaxed whitespace-pre-wrap text-slate-800">
          {enhanceResult.rewrittenResume}
        </pre>
      )}
    </section>
  );
}
