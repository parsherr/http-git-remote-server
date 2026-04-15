"use client";

import Link from "next/link";
import type { TreeEntry } from "@/types/git";
import { formatBytes } from "@/lib/utils/format";

interface FileTreeTableProps {
  entries: TreeEntry[];
  owner: string;
  repo: string;
  currentRef: string;
  currentPath: string;
}

export default function FileTreeTable({
  entries,
  owner,
  repo,
  currentRef,
  currentPath,
}: FileTreeTableProps) {
  function buildPath(name: string, type: string) {
    const prefix = type === "tree" ? "tree" : "blob";
    const fullPath = currentPath ? `${currentPath}/${name}` : name;
    return `/${owner}/${repo}/${prefix}/${currentRef}/${fullPath}`;
  }

  return (
    <div className="rounded-xl border border-[var(--color-border)] overflow-hidden">
      <table className="w-full text-sm">
        <tbody>
          {currentPath && (
            <tr className="border-b border-[var(--color-border)]">
              <td className="px-4 py-2.5" colSpan={2}>
                <Link
                  href={getParentPath(owner, repo, currentRef, currentPath)}
                  className="text-[var(--color-text-secondary)] hover:text-emerald-400 transition-colors"
                >
                  ..
                </Link>
              </td>
            </tr>
          )}
          {entries.map((entry) => (
            <tr
              key={entry.name}
              className="border-b border-[var(--color-border)] last:border-b-0 hover:bg-[var(--color-surface-hover)] transition-colors"
            >
              <td className="px-4 py-2.5">
                <Link
                  href={buildPath(entry.name, entry.type)}
                  className="flex items-center gap-3 text-[var(--color-text-secondary)] hover:text-emerald-400 transition-colors"
                >
                  {entry.type === "tree" ? (
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-[var(--color-text-muted)] shrink-0">
                      <path d="M22 19a2 2 0 01-2 2H4a2 2 0 01-2-2V5a2 2 0 012-2l5 0 2 3h9a2 2 0 012 2z" fill="currentColor" opacity="0.1" />
                      <path d="M22 19a2 2 0 01-2 2H4a2 2 0 01-2-2V5a2 2 0 012-2l5 0 2 3h9a2 2 0 012 2z" />
                    </svg>
                  ) : (
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-[var(--color-text-muted)] shrink-0">
                      <path d="M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z" />
                      <polyline points="14 2 14 8 20 8" />
                    </svg>
                  )}
                  <span className="truncate">{entry.name}</span>
                </Link>
              </td>
              <td className="px-4 py-2.5 text-right text-xs text-[var(--color-text-muted)] whitespace-nowrap">
                {entry.type === "blob" && entry.size > 0 ? formatBytes(entry.size) : ""}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function getParentPath(owner: string, repo: string, ref: string, currentPath: string) {
  const parts = currentPath.split("/");
  parts.pop();
  if (parts.length === 0) {
    return `/${owner}/${repo}`;
  }
  return `/${owner}/${repo}/tree/${ref}/${parts.join("/")}`;
}
