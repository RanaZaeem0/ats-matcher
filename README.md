# Pluggable Resume & Job-Description ATS Matcher

A production-structured, full-stack **Applicant Tracking System (ATS) Analyzer** built with **Go** (Vercel Serverless Functions + concurrent goroutine pipeline) and **React + TypeScript + Vite + Tailwind CSS**, structured as a single-repo monorepo for seamless deployment on **Vercel**.

---

## 1. Key Capabilities

- **Split-Screen Workspace & File Upload**: Paste plain-text Resume and Job Description side-by-side, upload/drag-and-drop **PDF (`.pdf`)**, **Word (`.docx`)**, or `.txt`/`.md` files for automatic structured text extraction and instant analysis, or load role-specific sample presets (`SoftwareEngineering`, `DataScience`, `ProductManagement`).
- **Concurrent Go Analysis Pipeline**: Fans out 4 independent evaluation rules concurrently across goroutines with `context.WithTimeout` (2s), buffered channel fan-in, panic recovery, and zero data races (`go test -race`).
- **Role-Specific Strategy Weighting**: Dynamically re-weights categories per target role (`SoftwareEngineering`, `DataScience`, `ProductManagement`).
- **Actionable ATS Report & Export**: Displays an overall weighted score (0–100), per-category score breakdown, matched vs. missing hard skills and keywords, weak bullet-point warnings, formatting hygiene checks, and an interactive rewrite checklist exportable as `.md` or `.json`.
- **AI Resume Rewrite Loop (`POST /api/enhance`)**: When a resume is uploaded it is scored, then a Command Code model rewrites it against the job description to close the detected hard-skill/keyword gaps. Each draft is **re-scored by the same Go pipeline**, and only the best-scoring draft is kept. The rewrite is constrained to never invent roles, dates, or credentials.

---

## 2. Repository Structure

```text
ats-matcher/
├── api/
│   ├── analyze.go               # Vercel Go HTTP handler (GET health + POST /api/analyze)
│   └── enhance.go               # Vercel Go HTTP handler for POST /api/enhance (AI rewrite)
├── apitest/                     # HTTP handler tests (kept out of api/ for Vercel's Go builder)
│   ├── analyze_test.go
│   └── enhance_test.go
├── cmd/
│   └── server/main.go           # Optional local Go HTTP runner (:8080) for non-Vercel dev
├── pkg/
│   ├── model/types.go           # DTOs, RoleProfile, RuleResult, ATSReport, AppError
│   ├── model/enhance.go         # EnhanceRequest / EnhanceResponse / EnhanceAttempt DTOs
│   ├── analysis/service.go      # Shared score-a-document service used by both handlers
│   ├── llm/client.go            # Command Code Provider API client (OpenAI-compatible)
│   ├── optimizer/optimizer.go   # Rewrite → re-score → keep-best loop
│   ├── tokenizer/
│   │   ├── text.go              # Tech-aware normalization, stop-words, n-grams, Levenshtein
│   │   └── text_test.go         # Tokenizer & fuzzy-match unit tests
│   ├── analyzer/
│   │   ├── analyzer.go          # Analyzer interface & ConcurrentPipeline (fan-out/fan-in)
│   │   ├── keyword_rule.go      # Exact & fuzzy keyword match density + stuffing guard
│   │   ├── skillgap_rule.go     # Curated skill catalog + alias resolution (Go/Golang, k8s)
│   │   ├── actionverb_rule.go   # Strong vs. passive verbs & quantified metric regex
│   │   ├── format_rule.go       # Contact info, ATS headers, word count, bullet hygiene
│   │   └── analyzer_test.go     # Table-driven rule tests + 32-goroutine -race stress test
│   ├── strategy/
│   │   ├── weight_strategy.go   # WeightStrategy interface + SWE, DataScience, PM strategies
│   │   └── strategy_test.go     # Parameterized strategy validation tests
│   └── report/
│       ├── builder.go           # Fluent ATSReportBuilder + Markdown generator
│       └── builder_test.go      # Builder assembly & weighted score tests
├── web/                         # React + Vite + Tailwind CSS frontend
│   ├── src/
│   │   ├── services/
│   │   │   ├── atsClient.ts             # Facade over fetch('/api/analyze')
│   │   │   └── documentExtractor.ts     # PDF (pdfjs-dist) & Word (.docx via mammoth) extractor
│   │   ├── store/useAnalysisStore.ts    # Observer / Pub-Sub reactive store
│   │   ├── components/
│   │   │   ├── SplitEditor.tsx          # Split Resume/JD editor + presets + validation
│   │   │   ├── ScoreDashboard.tsx       # Semantic score ring, category bars, role switcher
│   │   │   ├── KeywordGapPanel.tsx      # Matched/Missing badges + bullet/format warnings
│   │   │   └── ChecklistExport.tsx      # Interactive checklist + Copy/Download (.md/.json)
│   │   ├── data/samples.ts              # Role-tailored sample resumes & job descriptions
│   │   ├── types/ats.ts                 # TypeScript contracts mirroring Go DTOs
│   │   └── App.tsx
│   └── package.json
├── go.mod
├── vercel.json                  # Rewrites /api/(.*) -> /api/$1 and /(.*) -> /web/dist/$1
└── README.md
```

---

## 3. SOLID Principles & Design Patterns

| Pattern | Location | Justification |
| :--- | :--- | :--- |
| **Composite / Pipeline** | `pkg/analyzer/analyzer.go` (`ConcurrentPipeline`) | Treats a collection of pluggable `Analyzer` implementations uniformly via `RunAll`, supporting runtime registration (`Add`) without modifying pipeline orchestration (Open/Closed Principle). |
| **Strategy** | `pkg/strategy/weight_strategy.go` (`WeightStrategy`) | Encapsulates interchangeable role-scoring weight tables (`SoftwareEngineeringStrategy`, `DataScienceStrategy`, `ProductManagementStrategy`) behind a single interface. |
| **Builder** | `pkg/report/builder.go` (`ATSReportBuilder`) | Separates step-by-step construction of `ATSReport` (`.WithRuleResults()`, `.WithWeightedScore()`, `.WithMissingKeywords()`, `.WithActionChecklist()`, `.Build()`) from domain rule logic. |
| **Facade** | `web/src/services/atsClient.ts` (`ATSClient`) | Hides HTTP headers, `AbortController` cancellation, and structured error decoding behind clean `analyze()` and `health()` methods. |
| **Observer / Pub-Sub** | `web/src/store/useAnalysisStore.ts` (`AnalysisStore`) | Centralizes reactive state and notifies subscribed UI panels via `useSyncExternalStore` whenever scores, role selection, or checklist toggles change. |

### SOLID Highlights
- **Single Responsibility**: Tokenization (`tokenizer`), rule evaluation (`analyzer`), role weighting (`strategy`), and report assembly (`report`) are strictly decoupled.
- **Interface Segregation & Dependency Inversion**: `ConcurrentPipeline` depends only on the minimal `Analyzer` interface; `ATSReportBuilder` depends only on the `WeightStrategy` interface.

---

## 4. UML Diagrams

### Class Diagram

```mermaid
classDiagram
    class Analyzer {
        <<interface>>
        +Name() string
        +Analyze(ctx, resume, jd) (RuleResult, error)
    }

    class ConcurrentPipeline {
        -analyzers []Analyzer
        -timeout time.Duration
        +Add(a Analyzer)
        +RunAll(ctx, resume, jd) ([]RuleResult, error)
    }

    class KeywordRule
    class SkillGapRule
    class ActionVerbRule
    class FormatRule

    Analyzer <|.. KeywordRule
    Analyzer <|.. SkillGapRule
    Analyzer <|.. ActionVerbRule
    Analyzer <|.. FormatRule
    ConcurrentPipeline o-- Analyzer : executes concurrently

    class WeightStrategy {
        <<interface>>
        +RoleName() string
        +Weights() map~string,float64~
    }

    class SoftwareEngineeringStrategy
    class DataScienceStrategy
    class ProductManagementStrategy

    WeightStrategy <|.. SoftwareEngineeringStrategy
    WeightStrategy <|.. DataScienceStrategy
    WeightStrategy <|.. ProductManagementStrategy

    class ATSReportBuilder {
        -report ATSReport
        +WithRuleResults(results) *ATSReportBuilder
        +WithWeightedScore(strat) *ATSReportBuilder
        +WithMissingKeywords() *ATSReportBuilder
        +WithActionChecklist() *ATSReportBuilder
        +Build() (ATSReport, error)
    }

    ATSReportBuilder ..> WeightStrategy : uses
```

### Sequence Diagram (Concurrent Fan-Out / Fan-In)

```mermaid
sequenceDiagram
    actor User
    participant UI as React Store + SplitEditor
    participant API as POST /api/analyze
    participant Tok as tokenizer.Parse
    participant Pipe as ConcurrentPipeline
    participant R1 as KeywordRule (goroutine)
    participant R2 as SkillGapRule (goroutine)
    participant R3 as ActionVerbRule (goroutine)
    participant R4 as FormatRule (goroutine)
    participant Builder as ATSReportBuilder

    User->>UI: Click "Analyze ATS Match"
    UI->>API: POST JSON {resumeText, jobDescription, role}
    API->>API: Validate <= 50KB, non-empty, >= 5 words, role
    API->>Tok: Parse(resumeText) & Parse(jobDescription)
    API->>Pipe: RunAll(ctx, resumeDoc, jdDoc)
    Note over Pipe: context.WithTimeout(ctx, 2s) + buffered channel(4)

    par Fan-Out Goroutines
        Pipe->>R1: go Analyze()
        Pipe->>R2: go Analyze()
        Pipe->>R3: go Analyze()
        Pipe->>R4: go Analyze()
    end

    R1-->>Pipe: ch <- RuleResult (keywords)
    R2-->>Pipe: ch <- RuleResult (hard_skills)
    R3-->>Pipe: ch <- RuleResult (action_verbs)
    R4-->>Pipe: ch <- RuleResult (formatting)

    Note over Pipe: Fan-In ordered by index, panic/timeout safe
    Pipe-->>API: []RuleResult
    API->>Builder: WithRuleResults -> WithWeightedScore -> WithMissingKeywords -> WithActionChecklist -> Build
    Builder-->>API: ATSReport + MarkdownReport
    API-->>UI: 200 OK JSON
    UI-->>User: Update ScoreDashboard, KeywordGapPanel, ChecklistExport
```

---

## 5. Role Weighting Matrix

| Category | `SoftwareEngineering` | `DataScience` | `ProductManagement` |
| :--- | :---: | :---: | :---: |
| **Hard Skills** (`hard_skills`) | **40%** | 35% | 15% |
| **Keywords** (`keywords`) | 30% | **40%** | 30% |
| **Action Verbs & Impact** (`action_verbs`) | 20% | 15% | **40%** |
| **Formatting Hygiene** (`formatting`) | 10% | 10% | 15% |

---

## 6. Two-Person Team Contribution Breakdown (SCD Project)

- **Member A — Go Core, Concurrency & API (`api/`, `pkg/`, `cmd/`)**
  - Designed domain DTOs, validation bounds (50KB payload limit, min word count), and structured `AppError` responses (`pkg/model`).
  - Built tech-aware tokenizer (`C++`, `C#`, `Node.js`, `CI/CD`), stop-word filter, n-gram extractor, and bounded Levenshtein fuzzy matching (`pkg/tokenizer`).
  - Implemented `Analyzer` interface, `ConcurrentPipeline` fan-out/fan-in goroutine orchestrator with timeout & panic isolation, and all 4 rules (`pkg/analyzer`).
  - Implemented `WeightStrategy` implementations (`pkg/strategy`), fluent `ATSReportBuilder` (`pkg/report`), Vercel Go serverless handler (`api/analyze.go`), and full `-race` test suite.
- **Member B — Interactive Frontend, State Store & Vercel Integration (`web/`, `vercel.json`, `README.md`)**
  - Implemented `ATSClient` HTTP facade (`web/src/services/atsClient.ts`) and `AnalysisStore` Observer/Pub-Sub state manager (`web/src/store/useAnalysisStore.ts`).
  - Built `SplitEditor` with side-by-side Resume/JD panes, role-tailored sample presets, word/KB telemetry, and post-interaction validation.
  - Built `ScoreDashboard` (semantic circular `<progress>` ring, role strategy switcher, rule breakdown bars), `KeywordGapPanel`, and `ChecklistExport` (clipboard copy + `.md`/`.json` export).
  - Configured Vite dev proxy, single-repo `vercel.json` routing, and architecture documentation.

---

## 7. Running Locally & Testing

### Configure the LLM provider

`POST /api/enhance` rewrites the resume with an OpenAI-compatible chat API. Two providers are
supported, selected from the environment — never commit keys:

| Provider | Key variable | Default model | Notes |
| :--- | :--- | :--- | :--- |
| **Gemini** (default when a Gemini key is set) | `GEMINI_API_KEY` | `gemini-3.6-flash` | Uses `https://generativelanguage.googleapis.com/v1beta/openai`. Works with Google AI Studio keys (`AQ.…` / `AIza…`). |
| Command Code Provider API | `COMMAND_CODE_API_KEY` | `deepseek/deepseek-v4.1-flash` | Needs plan credits; the Go plan without credits returns `403 upgrade_required`. |

```bash
cp .env.example .env
# then set GEMINI_API_KEY=... in .env
```

- `GEMINI_API_KEY` wins; otherwise `COMMAND_CODE_API_KEY` is used, and an `AQ.`/`AIza` prefixed
  Command Code value is auto-detected as Gemini.
- Force a provider with `LLM_PROVIDER=gemini|commandcode`; override the model with
  `GEMINI_MODEL` / `COMMAND_CODE_MODEL`.
- Placeholder-looking values (e.g. `AIzaSyYourActualKeyHere`) are ignored rather than sent,
  so a stale exported variable cannot silently break rewriting.
- Locally, `cmd/server` loads `.env` (file values win over inherited shell values).
  On Vercel, set the same variables under **Project → Settings → Environment Variables**.

### Backend Unit & Concurrency Race Tests
```bash
go test -v -race -cover ./...
```

### Option A: Local Dev Servers (Go + Vite)
Terminal 1 (Go API on `:8080`):
```bash
go run ./cmd/server
```
Terminal 2 (Vite React dev server on `:5173`, proxying `/api` to `:8080`):
```bash
cd web
npm install
npm run dev
```

### Option B: Vercel CLI Local Preview & Deployment
```bash
vercel dev
# Deploy to production:
vercel --prod
```
