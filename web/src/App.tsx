import { FileSearch } from 'lucide-react';
import { SplitEditor } from './components/SplitEditor';
import { ScoreDashboard } from './components/ScoreDashboard';
import { ResumeEnhancer } from './components/ResumeEnhancer';
import { KeywordGapPanel } from './components/KeywordGapPanel';
import { ChecklistExport } from './components/ChecklistExport';

export function App() {
  return (
    <div className="min-h-screen bg-[#F4F5F7] text-slate-900">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4 px-4 py-3.5 sm:px-6 lg:px-8">
          <div className="flex items-center gap-3">
            <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-slate-900 text-white">
              <FileSearch className="h-4.5 w-4.5" aria-hidden="true" />
            </div>
            <div>
              <h1 className="text-base font-semibold tracking-tight text-slate-900 sm:text-lg">
                ATS Resume &amp; Job-Description Matcher
              </h1>
              <p className="text-xs text-slate-500">
                Concurrent Go rule engine with role-weighted scoring and gap diagnostics
              </p>
            </div>
          </div>

          <div className="flex items-center gap-2 text-xs text-slate-500">
            <span className="inline-block h-2 w-2 rounded-full bg-emerald-600" aria-hidden="true" />
            <span>Supports PDF, Word (.docx), &amp; Plain Text</span>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-7xl space-y-5 px-4 py-6 sm:px-6 lg:px-8">
        <SplitEditor />
        <ScoreDashboard />
        <ResumeEnhancer />
        <KeywordGapPanel />
        <ChecklistExport />
      </main>
    </div>
  );
}

export default App;
