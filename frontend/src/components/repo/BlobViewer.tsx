"use client";

import { formatBytes } from "@/lib/utils/format";
import { getLanguageFromPath } from "@/lib/utils/language";

interface BlobViewerProps {
  name: string;
  path: string;
  content: string;
  size: number;
  isBinary: boolean;
  isTruncated: boolean;
}

export default function BlobViewer({
  name,
  path,
  content,
  size,
  isBinary,
  isTruncated,
}: BlobViewerProps) {
  const language = getLanguageFromPath(path);
  const lines = content.split("\n");

  if (isBinary) {
    return (
      <div className="rounded-xl border border-[var(--color-border)] bg-[var(--color-surface)] p-8 text-center">
        <p className="text-[var(--color-text-muted)]">
          Binary file ({formatBytes(size)}) — cannot be displayed.
        </p>
      </div>
    );
  }

  return (
    <div className="rounded-xl border border-[var(--color-border)] overflow-hidden">
      {/* File header */}
      <div className="flex items-center justify-between px-4 py-2.5 border-b border-[var(--color-border)] bg-[var(--color-surface)]">
        <div className="flex items-center gap-2 text-sm text-[var(--color-text-secondary)]">
          <span>{lines.length} lines</span>
          <span className="text-[var(--color-text-muted)]">·</span>
          <span>{formatBytes(size)}</span>
          <span className="text-[var(--color-text-muted)]">·</span>
          <span className="text-[var(--color-text-muted)]">{language}</span>
        </div>
      </div>

      {/* Code */}
      <div className="code-viewer overflow-x-auto bg-[var(--color-bg)]">
        <table className="w-full">
          <tbody>
            {lines.map((line, i) => (
              <tr key={i} className="hover:bg-[var(--color-surface-hover)]/30">
                <td className="line-number px-4 py-0 select-none align-top whitespace-nowrap">
                  {i + 1}
                </td>
                <td className="px-4 py-0 whitespace-pre">
                  {line || " "}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {isTruncated && (
        <div className="px-4 py-3 border-t border-[var(--color-border)] bg-[var(--color-surface)] text-center">
          <p className="text-xs text-[var(--color-text-muted)]">
            File truncated. Only showing first 1 MB.
          </p>
        </div>
      )}
    </div>
  );
}
