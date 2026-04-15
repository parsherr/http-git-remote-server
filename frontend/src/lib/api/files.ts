import { get } from "./client";
import type { ApiResponse } from "@/types/api";
import type { TreeEntry, BlobContent } from "@/types/git";

export function getTree(owner: string, repo: string, ref: string, path = "") {
  const p = path ? `/${path}` : "";
  return get<ApiResponse<{ entries: TreeEntry[] }>>(
    `/api/repos/${owner}/${repo}/tree/${ref}${p}`
  );
}

export function getBlob(owner: string, repo: string, ref: string, path: string) {
  return get<ApiResponse<BlobContent>>(
    `/api/repos/${owner}/${repo}/blob/${ref}/${path}`
  );
}

export function getRawUrl(owner: string, repo: string, ref: string, path: string) {
  const base = process.env.NEXT_PUBLIC_API_URL || "";
  return `${base}/api/repos/${owner}/${repo}/raw/${ref}/${path}`;
}
