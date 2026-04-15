"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import { getTree } from "@/lib/api/files";
import { getBranches } from "@/lib/api/branches";
import type { TreeEntry, BranchInfo } from "@/types/git";
import Spinner from "@/components/ui/Spinner";
import BranchSelector from "@/components/repo/BranchSelector";
import FileTreeTable from "@/components/repo/FileTreeTable";

export default function TreePage() {
  const params = useParams();
  const owner = params.owner as string;
  const repo = params.repo as string;
  const ref = params.ref as string;
  const pathParts = (params.path as string[]) || [];
  const currentPath = pathParts.join("/");

  const [entries, setEntries] = useState<TreeEntry[]>([]);
  const [branches, setBranches] = useState<BranchInfo[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function load() {
      try {
        const [treeRes, branchRes] = await Promise.all([
          getTree(owner, repo, ref, currentPath),
          getBranches(owner, repo),
        ]);
        setEntries(treeRes.data?.entries || []);
        setBranches(branchRes.data?.branches || []);
      } catch {
        setEntries([]);
      } finally {
        setLoading(false);
      }
    }
    load();
  }, [owner, repo, ref, currentPath]);

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[40vh]">
        <Spinner />
      </div>
    );
  }

  // Breadcrumb
  const pathSegments = currentPath ? currentPath.split("/") : [];

  return (
    <div className="space-y-4">
      <div className="flex items-center gap-3 flex-wrap">
        <BranchSelector
          branches={branches}
          currentRef={ref}
          onSelect={() => {}}
        />
        {pathSegments.length > 0 && (
          <div className="flex items-center gap-1 text-sm">
            <a href={`/${owner}/${repo}`} className="text-emerald-400 hover:text-emerald-300 transition-colors">
              {repo}
            </a>
            {pathSegments.map((seg, i) => (
              <span key={i} className="flex items-center gap-1">
                <span className="text-[var(--color-text-muted)]">/</span>
                <span className={i === pathSegments.length - 1 ? "text-[var(--color-text)]" : "text-emerald-400"}>
                  {seg}
                </span>
              </span>
            ))}
          </div>
        )}
      </div>

      <FileTreeTable
        entries={entries}
        owner={owner}
        repo={repo}
        currentRef={ref}
        currentPath={currentPath}
      />
    </div>
  );
}
