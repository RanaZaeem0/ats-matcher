import type { RoleProfile } from '../types/ats';

export const ROLE_LABELS: Record<RoleProfile, { label: string; summary: string }> = {
  SoftwareEngineering: {
    label: 'Software Engineering',
    summary: '40% Hard Skills • 30% Keywords • 20% Action Verbs • 10% Formatting',
  },
  DataScience: {
    label: 'Data Science',
    summary: '40% Keywords/Tools • 35% Hard Skills • 15% Action Verbs • 10% Formatting',
  },
  ProductManagement: {
    label: 'Product Management',
    summary: '40% Action Verbs & Impact • 30% Keywords • 15% Formatting • 15% Hard Skills',
  },
};

export const SAMPLE_RESUMES: Record<RoleProfile, string> = {
  SoftwareEngineering: `Jordan Patel
jordan.patel@example.com | (415) 555-0148 | https://github.com/jordanpatel | https://linkedin.com/in/jordanpatel

Summary
Backend Software Engineer with 4+ years of experience building high-throughput Go and TypeScript microservices, containerized cloud platforms, and low-latency REST/gRPC APIs.

Experience
Senior Software Engineer — CloudScale Labs (2023–Present)
- Architected distributed Go ingestion microservices handling 18k requests per second at 99.95% uptime.
- Reduced PostgreSQL p99 query latency by 44% using composite indexing and Redis read-through caching.
- Automated Docker and GitHub Actions CI/CD pipelines, cutting production deployment time by 55%.
- Responsible for mentoring 3 junior engineers and reviewing system design RFCs.

Software Engineer — FinPulse Systems (2021–2023)
- Built React and TypeScript operational dashboards consumed by 120 internal risk analysts.
- Migrated legacy monolith endpoints to Kubernetes workloads, saving $95k annually in AWS compute costs.
- Worked on unit testing coverage improvements across core payment settlement modules.

Skills
Go, TypeScript, React, PostgreSQL, Redis, Docker, Kubernetes, AWS, GitHub Actions, CI/CD, REST, gRPC, Unit Testing, Git

Education
B.S. in Computer Science — University of California, Davis`,

  DataScience: `Maya Lin
maya.lin@example.com | (206) 555-0192 | https://github.com/mayalin-ds

Summary
Applied Data Scientist specializing in machine learning pipelines, NLP classification models, experimentation, and scalable Python feature engineering on cloud data warehouses.

Experience
Data Scientist — ShopStream Analytics (2023–Present)
- Built PyTorch and Scikit-learn churn prediction models improving retention campaign ROI by 28%.
- Engineered automated Airflow and dbt feature pipelines processing 40M daily events in Snowflake.
- Designed A/B testing frameworks across checkout funnels, driving $1.4M in incremental annualized revenue.
- Helped with stakeholder dashboard reporting in Looker.

Junior Data Analyst — MetricWave (2021–2023)
- Developed SQL and Pandas cohort analyses identifying key onboarding drop-off segments.
- Automated weekly anomaly detection scripts reducing manual QA effort by 12 hours per week.

Skills
Python, SQL, PyTorch, Scikit-learn, Pandas, NumPy, Airflow, dbt, Snowflake, A/B Testing, Machine Learning, NLP, Looker, Statistics

Education
M.S. in Data Science — University of Washington`,

  ProductManagement: `Elena Rostova
elena.rostova@example.com | (646) 555-0174 | https://linkedin.com/in/elenarostova

Summary
Product Manager with 5 years of B2B SaaS experience leading cross-functional engineering and design squads from discovery through enterprise launch.

Experience
Senior Product Manager — FlowGrid SaaS (2023–Present)
- Spearheaded self-serve onboarding redesign, increasing trial-to-paid conversion by 32% ($2.1M ARR impact).
- Defined quarterly OKRs and multi-quarter product strategy across 3 engineering squads (18 engineers).
- Launched real-time analytics workspace in partnership with Figma design leads, achieving 68% DAU adoption.
- Responsible for weekly executive roadmap reviews and customer advisory board sessions.

Product Manager — LedgerSync (2020–2023)
- Prioritized API webhook platform backlog in Jira, accelerating enterprise partner integrations by 3x.
- Conducted 60+ customer discovery interviews and A/B testing experiments to validate pricing tiers.

Skills
Product Strategy, Roadmapping, OKRs, A/B Testing, Agile, Scrum, Jira, Figma, SQL, Mixpanel, Amplitude

Education
B.A. in Economics — New York University`,
};

export const SAMPLE_JDS: Record<RoleProfile, string> = {
  SoftwareEngineering: `Senior Backend Software Engineer (Distributed Systems)
We are looking for a Software Engineer to design and scale resilient backend services and developer infrastructure.

Requirements:
- Strong proficiency in Go (Golang) and TypeScript/React for full-stack observability tooling.
- Hands-on production experience with Kubernetes, Docker, Terraform, and AWS cloud infrastructure.
- Deep knowledge of PostgreSQL, Redis, Kafka, REST, and gRPC microservices architecture.
- Experience automating CI/CD pipelines with GitHub Actions and maintaining high Unit Testing coverage.
- Track record optimizing API latency, throughput, and system reliability at scale.`,

  DataScience: `Senior Data Scientist — ML & Experimentation
Join our Applied AI & Analytics group to build production machine learning models and causal experimentation pipelines.

Requirements:
- 3+ years of experience with Python, SQL, PyTorch, Scikit-learn, Pandas, and NumPy.
- Proven background deploying NLP or LLM-powered workflows and Feature Engineering pipelines using Airflow, dbt, and Spark.
- Experience with BigQuery or Snowflake, MLOps monitoring, and statistical A/B Testing.
- Ability to communicate quantified model impact and partner closely with product and engineering teams.`,

  ProductManagement: `Lead Product Manager — Growth & Platform
We are hiring a Lead Product Manager to own our enterprise workflow platform and self-serve activation funnel.

Requirements:
- 4+ years leading B2B SaaS Product Strategy, Roadmapping, and outcome-driven OKRs in an Agile / Scrum environment.
- Strong analytical rigor using SQL, Mixpanel, Amplitude, and A/B Testing to drive conversion and retention metrics.
- Experience collaborating closely with UX designers in Figma and engineering teams in Jira.
- Demonstrated ability to quantify business impact (ARR growth, activation lift, latency/time savings) and communicate clearly with executives.`,
};
