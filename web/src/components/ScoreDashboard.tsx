import type { CSSProperties } from 'react';
import { Gauge, Cpu, Clock } from 'lucide-react';
import { analysisStore, useAnalysisStore } from '../store/useAnalysisStore';
import { ROLE_LABELS } from '../data/samples';
import type { RoleProfile } from '../types/ats';

const CATEGORY_META: Record<string, { label: string; color: string }> = {
  hard_skills: { label: 'Hard & Technical Skills', color: '#38bdf8' },
  keywords: { label: 'Keyword Density & Alignment', color: '#818cf8' },
  action_verbs: { label: 'Action Verbs & Quantified Impact', color: '#34d399' },
  formatting: { label: 'ATS Formatting & Hygiene', color: '#fbbf24' },
};

function getRingColor(score: number): string {
  if (score >= 85) return '#10b981';
  if (score >= 70) return '#38bdf8';
  if (score >= 55) return '#f59e0b';
  return '#f43f5e';
}

export function ScoreDashboard() {
  const { report, role, isLoading } = useAnalysisStore();

  if (!report) {
    return (
      <section
        aria-label="ATS Score Dashboard"
        className="flex flex-col items-center justify-center rounded-2xl border border-dashed border-slate-800 bg-slate-900/40 px-6 py-12 text-center"
      >
        <Gauge className="mb-3 h-10 w-10 text-slate-600" aria-hidden="true" />
        <h2 className="text-base font-semibold text-slate-200">
          Ready for Concurrent ATS Evaluation
        </h2>
        <p className="mt-1 max-w-md text-sm text-slate-400">
          Paste a resume and job description (or load a sample pair) and click{' '}
          <span className="font-medium text-indigo-300">Analyze ATS Match</span> to fan out 4
          concurrent Go analyzer rules.
        </p>
      </section>
    );
  }

  const roundedScore = Math.round(report.overallScore);
  const ringStyle = {
    '--value': roundedScore,
    '--fill-color': getRingColor(report.overallScore),
  } as CSSProperties;

  return (
    <section
      aria-label="ATS Score Dashboard"
      className="rounded-2xl border border-slate-800 bg-slate-900/70 p-6 shadow-xl"
    >
      <div className="flex flex-col gap-6 lg:flex-row lg:items-center lg:justify-between">
        {/* Overall Semantic Progress Ring */}
        <div className="flex flex-col items-center gap-5 sm:flex-row">
          <div className="progress-ring-wrapper shrink-0">
            <progress
              value={roundedScore}
              max={100}
              aria-label="Overall ATS Match Score"
              aria-valuetext={`${report.overallScore.toFixed(1)} out of 100, ${report.grade}`}
              className="progress-ring"
              style={ringStyle}
            />
            <div className="progress-ring-content" aria-hidden="true">
              <span className="text-3xl font-bold tracking-tight text-white">
                {report.overallScore.toFixed(1)}
              </span>
              <span className="text-[11px] font-semibold tracking-wider text-slate-400 uppercase">
                / 100
              </span>
            </div>
          </div>

          <div className="space-y-2 text-center sm:text-left">
            <div className="inline-flex items-center gap-2 rounded-full border border-slate-700 bg-slate-950 px-3 py-1 text-xs font-semibold text-slate-200">
              <span>{report.grade}</span>
            </div>
            <h2 className="text-xl font-bold text-white">
              {ROLE_LABELS[report.role].label} Strategy
            </h2>
            <p className="text-xs text-slate-400">{ROLE_LABELS[report.role].summary}</p>
            <div className="flex flex-wrap items-center justify-center gap-3 pt-1 text-xs text-slate-400 sm:justify-start">
              <span className="inline-flex items-center gap-1">
                <Cpu className="h-3.5 w-3.5 text-indigo-400" aria-hidden="true" />
                {report.ruleResults.length} concurrent goroutine rules
              </span>
              <span className="inline-flex items-center gap-1">
                <Clock className="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
                {report.processingTimeMs} ms total
              </span>
            </div>
          </div>
        </div>

        {/* Interactive Strategy Role Switcher */}
        <div className="flex flex-col gap-2 lg:items-end">
          <span className="text-xs font-semibold tracking-wider text-slate-400 uppercase">
            Switch Role Weighting Strategy
          </span>
          <div className="flex flex-wrap gap-2" role="group" aria-label="Role strategy switcher">
            {(Object.keys(ROLE_LABELS) as RoleProfile[]).map((key) => {
              const active = role === key;
              return (
                <button
                  key={key}
                  type="button"
                  disabled={isLoading}
                  aria-pressed={active}
                  onClick={() => void analysisStore.setRole(key, true)}
                  className={`rounded-lg px-3 py-1.5 text-xs font-medium transition focus-visible:ring-2 focus-visible:ring-indigo-400 focus-visible:outline-none ${
                    active
                      ? 'bg-indigo-600 text-white shadow-sm shadow-indigo-600/30'
                      : 'border border-slate-700 bg-slate-950 text-slate-300 hover:border-slate-600 hover:text-white'
                  }`}
                >
                  {ROLE_LABELS[key].label}
                </button>
              );
            })}
          </div>
        </div>
      </div>

      {/* Category Breakdown Bars */}
      <div className="mt-6 grid grid-cols-1 gap-4 border-t border-slate-800 pt-6 md:grid-cols-2">
        {report.ruleResults.map((rule) => {
          const meta = CATEGORY_META[rule.category] ?? {
            label: rule.ruleName,
            color: '#818cf8',
          };
          const weightPct = Math.round(rule.weight * 100);
          return (
            <div
              key={rule.ruleName}
              className="rounded-xl border border-slate-800/80 bg-slate-950/60 p-4"
            >
              <div className="mb-2 flex items-center justify-between gap-2">
                <div>
                  <h3 className="text-sm font-semibold text-slate-100">{meta.label}</h3>
                  <p className="text-xs text-slate-400">
                    Rule: <code className="text-slate-300">{rule.ruleName}</code> • Weight{' '}
                    {weightPct}% • {rule.durationMs}ms
                  </p>
                </div>
                <div className="text-right">
                  <span className="text-base font-bold text-white">
                    {rule.score.toFixed(1)}
                  </span>
                  <span className="text-xs text-slate-400"> / 100</span>
                  <p className="text-[11px] text-slate-400">
                    +{rule.weightedScore.toFixed(1)} pts
                  </p>
                </div>
              </div>

              <progress
                value={Math.round(rule.score)}
                max={100}
                aria-label={`${meta.label} score`}
                aria-valuetext={`${rule.score.toFixed(1)} out of 100`}
                className="category-bar"
                style={{ '--progress-bar-fill': meta.color } as CSSProperties}
              />

              {rule.suggestions && rule.suggestions.length > 0 && (
                <p className="mt-2.5 text-xs leading-relaxed text-slate-300">
                  {rule.suggestions[0]}
                </p>
              )}
            </div>
          );
        })}
      </div>
    </section>
  );
}
