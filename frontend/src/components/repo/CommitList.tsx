"use client";

import Link from "next/link";
import type { CommitInfo } from "@/types/git";
import { formatRelativeDate, truncateSHA } from "@/lib/utils/format";
import Avatar from "@/components/ui/Avatar";

interface CommitListProps {
  commits: CommitInfo[];
  owner: string;
  repo: string;
  currentRef: string;
}

export default function CommitList({ commits, owner, repo, currentRef }: CommitListProps) {
  return (
    <div className="space-y-1">
      {commits.map((commit) => (
        <div
          key={commit.sha}
          className="flex items-start justify-between gap-4 p-4 rounded-xl border border-[var(--color-border)] hover:border-[var(--color-border-hover)] bg-[var(--color-surface)] hover:bg-[var(--color-surface-hover)] transition-all"
        >
          <div className="flex items-start gap-3 min-w-0">
            <Avatar name={commit.author_name} size="sm" />
            <div className="min-w-0">
              <Link
                href={`/${owner}/${repo}/commits/sha/${commit.sha}`}
                className="text-sm font-medium text-[var(--color-text)] hover:text-emerald-400 transition-colors line-clamp-1"
              >
                {commit.message.split("\n")[0]}
              </Link>
              <p className="text-xs text-[var(--color-text-muted)] mt-0.5">
                {commit.author_name} committed {formatRelativeDate(commit.authored_at)}
              </p>
            </div>
          </div>

          <Link
            href={`/${owner}/${repo}/commits/sha/${commit.sha}`}
            className="shrink-0 px-2.5 py-1 rounded-md bg-[var(--color-bg)] border border-[var(--color-border)] font-mono text-xs text-[var(--color-text-muted)] hover:text-emerald-400 hover:border-emerald-500/30 transition-colors"
          >
            {truncateSHA(commit.sha)}
          </Link>
        </div>
      ))}
    </div>
  );
}
