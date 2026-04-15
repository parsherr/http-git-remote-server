"use client";

import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";

interface ReadmeViewerProps {
  content: string;
}

export default function ReadmeViewer({ content }: ReadmeViewerProps) {
  return (
    <div className="rounded-xl border border-[var(--color-border)] overflow-hidden">
      <div className="px-4 py-2.5 border-b border-[var(--color-border)] bg-[var(--color-surface)]">
        <h3 className="text-sm font-medium text-[var(--color-text-secondary)] flex items-center gap-2">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
            <path d="M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z" />
            <polyline points="14 2 14 8 20 8" />
          </svg>
          README.md
        </h3>
      </div>
      <div className="p-6 prose prose-invert prose-sm max-w-none prose-headings:text-[var(--color-text)] prose-p:text-[var(--color-text-secondary)] prose-a:text-emerald-400 prose-strong:text-[var(--color-text)] prose-code:text-emerald-300 prose-code:bg-[var(--color-surface-hover)] prose-code:px-1.5 prose-code:py-0.5 prose-code:rounded prose-code:text-sm prose-pre:bg-[var(--color-bg)] prose-pre:border prose-pre:border-[var(--color-border)]">
        <ReactMarkdown remarkPlugins={[remarkGfm]}>
          {content}
        </ReactMarkdown>
      </div>
    </div>
  );
}
