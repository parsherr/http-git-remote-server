"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import { getBlob, getRawUrl } from "@/lib/api/files";
import type { BlobContent } from "@/types/git";
import Spinner from "@/components/ui/Spinner";
import BlobViewer from "@/components/repo/BlobViewer";

export default function BlobPage() {
  const params = useParams();
  const owner = params.owner as string;
  const repo = params.repo as string;
  const ref = params.ref as string;
  const pathParts = (params.path as string[]) || [];
  const filePath = pathParts.join("/");

  const [blob, setBlob] = useState<BlobContent | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function load() {
      try {
        const res = await getBlob(owner, repo, ref, filePath);
        setBlob(res.data || null);
      } catch {
        setBlob(null);
      } finally {
        setLoading(false);
      }
    }
    load();
  }, [owner, repo, ref, filePath]);

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[40vh]">
        <Spinner />
      </div>
    );
  }

  if (!blob) {
    return (
      <div className="flex items-center justify-center min-h-[40vh]">
        <p className="text-[var(--color-text-muted)]">File not found</p>
      </div>
    );
  }

  // Breadcrumb
  const segments = filePath.split("/");

  return (
    <div className="space-y-4">
      {/* Breadcrumb */}
      <div className="flex items-center justify-between gap-4 flex-wrap">
        <div className="flex items-center gap-1 text-sm">
          <Link href={`/${owner}/${repo}`} className="text-emerald-400 hover:text-emerald-300">
            {repo}
          </Link>
          {segments.map((seg, i) => (
            <span key={i} className="flex items-center gap-1">
              <span className="text-[var(--color-text-muted)]">/</span>
              {i === segments.length - 1 ? (
                <span className="text-[var(--color-text)] font-medium">{seg}</span>
              ) : (
                <Link
                  href={`/${owner}/${repo}/tree/${ref}/${segments.slice(0, i + 1).join("/")}`}
                  className="text-emerald-400 hover:text-emerald-300"
                >
                  {seg}
                </Link>
              )}
            </span>
          ))}
        </div>

        <a
          href={getRawUrl(owner, repo, ref, filePath)}
          target="_blank"
          rel="noopener noreferrer"
          className="px-3 py-1.5 text-xs font-medium rounded-lg border border-[var(--color-border)] text-[var(--color-text-secondary)] hover:text-[var(--color-text)] hover:border-[var(--color-border-hover)] transition-colors"
        >
          Raw
        </a>
      </div>

      <BlobViewer
        name={blob.name}
        path={blob.path}
        content={blob.content}
        size={blob.size}
        isBinary={blob.is_binary}
        isTruncated={blob.is_truncated}
      />
    </div>
  );
}
