import { CheckCircle2, XCircle, AlertTriangle, ShieldAlert } from 'lucide-react';
import { useAnalysisStore } from '../store/useAnalysisStore';

export function KeywordGapPanel() {
  const { report } = useAnalysisStore();

  if (!report) {
    return null;
  }

  return (
    <section
      aria-label="Keyword and Skill Gap Analysis"
      className="grid grid-cols-1 gap-5 lg:grid-cols-2"
    >
      {/* Hard Skills Panel */}
      <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-5 shadow-lg">
        <h2 className="text-base font-semibold text-white">Hard Skills Coverage</h2>
        <p className="mt-0.5 text-xs text-slate-400">
          Technical &amp; domain tools extracted from the Job Description vs. Resume.
        </p>

        <div className="mt-4 space-y-4">
          <div>
            <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold tracking-wider text-emerald-400 uppercase">
              <CheckCircle2 className="h-3.5 w-3.5" aria-hidden="true" />
              Matched Skills ({report.matchedSkills.length})
            </h3>
            {report.matchedSkills.length > 0 ? (
              <div className="flex flex-wrap gap-1.5">
                {report.matchedSkills.map((skill) => (
                  <span
                    key={skill}
                    className="rounded-md border border-emerald-500/30 bg-emerald-500/10 px-2.5 py-1 text-xs font-medium text-emerald-200"
                  >
                    {skill}
                  </span>
                ))}
              </div>
            ) : (
              <p className="text-xs text-slate-500">No matching catalogued hard skills found.</p>
            )}
          </div>

          <div>
            <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold tracking-wider text-rose-400 uppercase">
              <XCircle className="h-3.5 w-3.5" aria-hidden="true" />
              Missing Skills ({report.missingSkills.length})
            </h3>
            {report.missingSkills.length > 0 ? (
              <div className="flex flex-wrap gap-1.5">
                {report.missingSkills.map((skill) => (
                  <span
                    key={skill}
                    className="rounded-md border border-rose-500/30 bg-rose-500/10 px-2.5 py-1 text-xs font-medium text-rose-200"
                  >
                    {skill}
                  </span>
                ))}
              </div>
            ) : (
              <p className="text-xs text-emerald-300/80">
                All detected hard skills from the JD are covered!
              </p>
            )}
          </div>
        </div>
      </div>

      {/* Keywords Panel */}
      <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-5 shadow-lg">
        <h2 className="text-base font-semibold text-white">Keyword Density &amp; Alignment</h2>
        <p className="mt-0.5 text-xs text-slate-400">
          Exact and fuzzy-matched terms (~Levenshtein / plural stems) from the target JD.
        </p>

        <div className="mt-4 space-y-4">
          <div>
            <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold tracking-wider text-indigo-300 uppercase">
              <CheckCircle2 className="h-3.5 w-3.5" aria-hidden="true" />
              Matched Keywords ({report.matchedKeywords.length})
            </h3>
            {report.matchedKeywords.length > 0 ? (
              <div className="flex flex-wrap gap-1.5">
                {report.matchedKeywords.map((kw) => (
                  <span
                    key={kw}
                    className="rounded-md border border-indigo-500/30 bg-indigo-500/10 px-2.5 py-1 text-xs font-medium text-indigo-200"
                  >
                    {kw}
                  </span>
                ))}
              </div>
            ) : (
              <p className="text-xs text-slate-500">No keywords matched.</p>
            )}
          </div>

          <div>
            <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold tracking-wider text-amber-300 uppercase">
              <XCircle className="h-3.5 w-3.5" aria-hidden="true" />
              Missing Keywords ({report.missingKeywords.length})
            </h3>
            {report.missingKeywords.length > 0 ? (
              <div className="flex flex-wrap gap-1.5">
                {report.missingKeywords.map((kw) => (
                  <span
                    key={kw}
                    className="rounded-md border border-amber-500/30 bg-amber-500/10 px-2.5 py-1 text-xs font-medium text-amber-200"
                  >
                    {kw}
                  </span>
                ))}
              </div>
            ) : (
              <p className="text-xs text-emerald-300/80">Strong keyword alignment achieved.</p>
            )}
          </div>
        </div>
      </div>

      {/* Weak Bullet & Formatting Warnings */}
      {(report.weakBulletWarnings.length > 0 || report.formatWarnings.length > 0) && (
        <div className="rounded-2xl border border-slate-800 bg-slate-900/70 p-5 shadow-lg lg:col-span-2">
          <h2 className="text-base font-semibold text-white">
            Bullet Impact &amp; Formatting Diagnostics
          </h2>
          <div className="mt-3 grid grid-cols-1 gap-4 md:grid-cols-2">
            {report.weakBulletWarnings.length > 0 && (
              <div className="rounded-xl border border-amber-500/30 bg-amber-500/5 p-4">
                <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold tracking-wider text-amber-300 uppercase">
                  <AlertTriangle className="h-3.5 w-3.5" aria-hidden="true" />
                  Weak Bullet Warnings ({report.weakBulletWarnings.length})
                </h3>
                <ul className="space-y-1.5 text-xs text-amber-100/90">
                  {report.weakBulletWarnings.map((warn, idx) => (
                    <li key={idx} className="leading-relaxed">
                      • {warn}
                    </li>
                  ))}
                </ul>
              </div>
            )}

            {report.formatWarnings.length > 0 && (
              <div className="rounded-xl border border-sky-500/30 bg-sky-500/5 p-4">
                <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold tracking-wider text-sky-300 uppercase">
                  <ShieldAlert className="h-3.5 w-3.5" aria-hidden="true" />
                  ATS Formatting Warnings ({report.formatWarnings.length})
                </h3>
                <ul className="space-y-1.5 text-xs text-sky-100/90">
                  {report.formatWarnings.map((warn, idx) => (
                    <li key={idx} className="leading-relaxed">
                      • {warn}
                    </li>
                  ))}
                </ul>
              </div>
            )}
          </div>
        </div>
      )}
    </section>
  );
}
