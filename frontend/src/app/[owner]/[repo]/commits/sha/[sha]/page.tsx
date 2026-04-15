"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import { getCommitDetail } from "@/lib/api/commits";
import type { CommitDetail } from "@/types/git";
import { formatRelativeDate } from "@/lib/utils/format";
import Spinner from "@/components/ui/Spinner";
import Avatar from "@/components/ui/Avatar";
import CommitDiff from "@/components/repo/CommitDiff";
import CopyButton from "@/components/ui/CopyButton";

export default function CommitDetailPage() {
  const params = useParams();
  const owner = params.owner as string;
  const repo = params.repo as string;
  const sha = params.sha as string;

  const [commit, setCommit] = useState<CommitDetail | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function load() {
      try {
        // We pass "main" as ref but the API uses sha to find the commit directly
        const res = await getCommitDetail(owner, repo, "main", sha);
        setCommit(res.data || null);
      } catch {
        setCommit(null);
      } finally {
        setLoading(false);
      }
    }
    load();
  }, [owner, repo, sha]);

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[40vh]">
        <Spinner />
      </div>
    );
  }

  if (!commit) {
    return (
      <div className="flex items-center justify-center min-h-[40vh]">
        <p className="text-[var(--color-text-muted)]">Commit not found</p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Commit header */}
      <div className="p-5 rounded-xl border border-[var(--color-border)] bg-[var(--color-surface)]">
        <h2 className="text-lg font-medium text-[var(--color-text)] mb-3 leading-snug">
          {commit.message}
        </h2>
        <div className="flex items-center gap-3 text-sm">
          <Avatar name={commit.author_name} size="sm" />
          <div>
            <span className="font-medium text-[var(--color-text)]">
              {commit.author_name}
            </span>
            <span className="text-[var(--color-text-muted)] ml-2">
              committed {formatRelativeDate(commit.authored_at)}
            </span>
          </div>
        </div>

        <div className="mt-3 flex items-center gap-2">
          <span className="font-mono text-xs text-[var(--color-text-muted)] bg-[var(--color-bg)] border border-[var(--color-border)] px-2.5 py-1 rounded-md">
            {commit.sha}
          </span>
          <CopyButton text={commit.sha} />
        </div>
      </div>

      {/* Diff */}
      {commit.diff && commit.diff.length > 0 ? (
        <CommitDiff files={commit.diff} />
      ) : (
        <p className="text-sm text-[var(--color-text-muted)] text-center py-8">
          No file changes in this commit.
        </p>
      )}
    </div>
  );
}
