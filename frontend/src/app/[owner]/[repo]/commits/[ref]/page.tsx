"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import { getCommitLog } from "@/lib/api/commits";
import type { CommitInfo } from "@/types/git";
import Spinner from "@/components/ui/Spinner";
import Pagination from "@/components/ui/Pagination";
import CommitList from "@/components/repo/CommitList";
import { COMMIT_PAGE_SIZE } from "@/lib/utils/constants";

export default function CommitLogPage() {
  const params = useParams();
  const owner = params.owner as string;
  const repo = params.repo as string;
  const ref = params.ref as string;

  const [commits, setCommits] = useState<CommitInfo[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function load() {
      setLoading(true);
      try {
        const res = await getCommitLog(owner, repo, ref, page, COMMIT_PAGE_SIZE);
        setCommits(res.data || []);
        setTotal(res.total);
      } catch {
        setCommits([]);
      } finally {
        setLoading(false);
      }
    }
    load();
  }, [owner, repo, ref, page]);

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[40vh]">
        <Spinner />
      </div>
    );
  }

  return (
    <div>
      <h2 className="text-lg font-semibold mb-4">
        Commits on <span className="font-mono text-emerald-400">{ref}</span>
      </h2>
      {commits.length === 0 ? (
        <p className="text-sm text-[var(--color-text-muted)] text-center py-8">
          No commits found.
        </p>
      ) : (
        <>
          <CommitList
            commits={commits}
            owner={owner}
            repo={repo}
            currentRef={ref}
          />
          <Pagination
            page={page}
            total={total}
            limit={COMMIT_PAGE_SIZE}
            onPageChange={setPage}
          />
        </>
      )}
    </div>
  );
}
