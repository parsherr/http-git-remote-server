import { get, put, del } from "./client";
import type { ApiResponse } from "@/types/api";

export function starRepo(owner: string, repo: string) {
  return put<void>(`/api/repos/${owner}/${repo}/star`);
}

export function unstarRepo(owner: string, repo: string) {
  return del<void>(`/api/repos/${owner}/${repo}/star`);
}

export function isStarred(owner: string, repo: string) {
  return get<ApiResponse<{ starred: boolean }>>(
    `/api/repos/${owner}/${repo}/star`
  );
}
