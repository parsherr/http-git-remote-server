"use client";

import { useState } from "react";
import type { DiffFile } from "@/types/git";

interface CommitDiffProps {
  files: DiffFile[];
}

const statusColors: Record<string, string> = {
  added: "text-emerald-400 bg-emerald-500/10",
  deleted: "text-red-400 bg-red-500/10",
  modified: "text-amber-400 bg-amber-500/10",
  renamed: "text-blue-400 bg-blue-500/10",
};

export default function CommitDiff({ files }: CommitDiffProps) {
  return (
    <div className="space-y-4">
      {/* File summary */}
      <div className="p-3 rounded-xl border border-[var(--color-border)] bg-[var(--color-surface)] text-sm text-[var(--color-text-muted)]">
        Showing {files.length} changed file{files.length !== 1 ? "s" : ""}
      </div>

      {/* Diffs */}
      {files.map((file, i) => (
        <DiffFileView key={i} file={file} />
      ))}
    </div>
  );
}

function DiffFileView({ file }: { file: DiffFile }) {
  const [collapsed, setCollapsed] = useState(false);
  const displayName = file.new_name || file.old_name;

  return (
    <div className="rounded-xl border border-[var(--color-border)] overflow-hidden">
      {/* File header */}
      <button
        onClick={() => setCollapsed(!collapsed)}
        className="w-full flex items-center justify-between px-4 py-2.5 bg-[var(--color-surface)] hover:bg-[var(--color-surface-hover)] transition-colors text-left"
      >
        <div className="flex items-center gap-2 min-w-0">
          <span className={`px-1.5 py-0.5 text-[10px] font-medium rounded ${statusColors[file.status] || ""}`}>
            {file.status}
          </span>
          <span className="text-sm font-mono text-[var(--color-text-secondary)] truncate">
            {displayName}
          </span>
          {file.status === "renamed" && file.old_name && (
            <span className="text-xs text-[var(--color-text-muted)]">
              ← {file.old_name}
            </span>
          )}
        </div>
        <svg
          width="14"
          height="14"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          className={`text-[var(--color-text-muted)] transition-transform ${collapsed ? "" : "rotate-180"}`}
        >
          <path d="M6 9l6 6 6-6" />
        </svg>
      </button>

      {/* Diff content */}
      {!collapsed && (
        <div className="code-viewer overflow-x-auto bg-[var(--color-bg)]">
          {file.hunks.map((hunk, hi) => (
            <div key={hi}>
              {hunk.lines.split("\n").map((line, li) => {
                let className = "px-4 py-0 whitespace-pre";
                if (line.startsWith("+")) {
                  className += " diff-added";
                } else if (line.startsWith("-")) {
                  className += " diff-deleted";
                }

                return (
                  <div key={li} className={className}>
                    {line || " "}
                  </div>
                );
              })}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
