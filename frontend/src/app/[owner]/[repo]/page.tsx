"use client";

import { useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import { getRepo } from "@/lib/api/repos";
import { getTree } from "@/lib/api/files";
import { getBlob } from "@/lib/api/files";
import { getBranches } from "@/lib/api/branches";
import type { Repository } from "@/types/repo";
import type { TreeEntry, BranchInfo } from "@/types/git";
import Spinner from "@/components/ui/Spinner";
import CopyButton from "@/components/ui/CopyButton";
import BranchSelector from "@/components/repo/BranchSelector";
import FileTreeTable from "@/components/repo/FileTreeTable";
import EmptyRepoGuide from "@/components/repo/EmptyRepoGuide";
import ReadmeViewer from "@/components/repo/ReadmeViewer";

export default function RepoHomePage() {
  const params = useParams();
  const router = useRouter();
  const owner = params.owner as string;
  const repo = params.repo as string;

  const [repoData, setRepoData] = useState<Repository | null>(null);
  const [entries, setEntries] = useState<TreeEntry[]>([]);
  const [branches, setBranches] = useState<BranchInfo[]>([]);
  const [currentRef, setCurrentRef] = useState("main");
  const [readme, setReadme] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    async function load() {
      try {
        const res = await getRepo(owner, repo);
        const repoInfo = res.data!;
        setRepoData(repoInfo);
        setCurrentRef(repoInfo.default_branch);

        if (repoInfo.is_empty) {
          setLoading(false);
          return;
        }

        const [branchRes, treeRes] = await Promise.all([
          getBranches(owner, repo),
          getTree(owner, repo, repoInfo.default_branch, ""),
        ]);

        setBranches(branchRes.data?.branches || []);
        setEntries(treeRes.data?.entries || []);

        // Try to load README
        const readmeEntry = (treeRes.data?.entries || []).find(
          (e) => e.name.toLowerCase() === "readme.md" && e.type === "blob"
        );
        if (readmeEntry) {
          try {
            const blobRes = await getBlob(owner, repo, repoInfo.default_branch, readmeEntry.name);
            if (blobRes.data && !blobRes.data.is_binary) {
              setReadme(blobRes.data.content);
            }
          } catch {
            // README load failure is non-critical
          }
        }
      } catch {
        setError("Repository not found");
      } finally {
        setLoading(false);
      }
    }
    load();
  }, [owner, repo]);

  async function handleBranchChange(branch: string) {
    setCurrentRef(branch);
    try {
      const treeRes = await getTree(owner, repo, branch, "");
      setEntries(treeRes.data?.entries || []);

      // Reload README
      const readmeEntry = (treeRes.data?.entries || []).find(
        (e) => e.name.toLowerCase() === "readme.md" && e.type === "blob"
      );
      if (readmeEntry) {
        const blobRes = await getBlob(owner, repo, branch, readmeEntry.name);
        if (blobRes.data && !blobRes.data.is_binary) {
          setReadme(blobRes.data.content);
        }
      } else {
        setReadme(null);
      }
    } catch {
      setEntries([]);
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[40vh]">
        <Spinner />
      </div>
    );
  }

  if (error || !repoData) {
    return (
      <div className="flex items-center justify-center min-h-[40vh]">
        <p className="text-[var(--color-text-muted)]">{error}</p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Repo info bar */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          {repoData.description && (
            <p className="text-sm text-[var(--color-text-muted)]">
              {repoData.description}
            </p>
          )}
        </div>
        <div className="flex items-center gap-2">
          <div className="flex items-center gap-1 px-3 py-1.5 rounded-lg bg-[var(--color-surface)] border border-[var(--color-border)] font-mono text-xs text-[var(--color-text-muted)] max-w-[280px]">
            <span className="truncate">{repoData.clone_url}</span>
            <CopyButton text={repoData.clone_url} />
          </div>
        </div>
      </div>

      {repoData.is_empty ? (
        <EmptyRepoGuide
          cloneUrl={repoData.clone_url}
          owner={owner}
          repo={repo}
        />
      ) : (
        <>
          {/* Branch selector + file tree */}
          <div className="space-y-3">
            <BranchSelector
              branches={branches}
              currentRef={currentRef}
              onSelect={handleBranchChange}
            />
            <FileTreeTable
              entries={entries}
              owner={owner}
              repo={repo}
              currentRef={currentRef}
              currentPath=""
            />
          </div>

          {/* README */}
          {readme && <ReadmeViewer content={readme} />}
        </>
      )}
    </div>
  );
}
