"use client";

import CopyButton from "@/components/ui/CopyButton";

interface EmptyRepoGuideProps {
  cloneUrl: string;
  owner: string;
  repo: string;
}

export default function EmptyRepoGuide({ cloneUrl, owner, repo }: EmptyRepoGuideProps) {
  return (
    <div className="space-y-6">
      <div className="p-4 rounded-xl border border-[var(--color-border)] bg-[var(--color-surface)]">
        <h3 className="text-sm font-medium text-[var(--color-text-secondary)] mb-3">
          Quick setup — clone this repository
        </h3>
        <div className="flex items-center gap-2 px-3 py-2 rounded-lg bg-[var(--color-bg)] border border-[var(--color-border)] font-mono text-sm text-[var(--color-text-muted)]">
          <span className="flex-1 truncate">{cloneUrl}</span>
          <CopyButton text={cloneUrl} />
        </div>
      </div>

      <div className="p-4 rounded-xl border border-[var(--color-border)] bg-[var(--color-surface)]">
        <h3 className="text-sm font-medium text-[var(--color-text-secondary)] mb-3">
          …or create a new repository on the command line
        </h3>
        <pre className="text-sm text-[var(--color-text-muted)] font-mono leading-relaxed overflow-x-auto">
{`echo "# ${repo}" >> README.md
git init
git add README.md
git commit -m "first commit"
git branch -M main
git remote add origin ${cloneUrl}
git push -u origin main`}
        </pre>
      </div>

      <div className="p-4 rounded-xl border border-[var(--color-border)] bg-[var(--color-surface)]">
        <h3 className="text-sm font-medium text-[var(--color-text-secondary)] mb-3">
          …or push an existing repository from the command line
        </h3>
        <pre className="text-sm text-[var(--color-text-muted)] font-mono leading-relaxed overflow-x-auto">
{`git remote add origin ${cloneUrl}
git branch -M main
git push -u origin main`}
        </pre>
      </div>
    </div>
  );
}
