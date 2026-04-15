import { get } from "./client";
import type { ApiResponse, PaginatedResponse } from "@/types/api";
import type { CommitInfo, CommitDetail } from "@/types/git";

export function getCommitLog(
  owner: string,
  repo: string,
  ref: string,
  page = 1,
  limit = 30
) {
  return get<PaginatedResponse<CommitInfo[]>>(
    `/api/repos/${owner}/${repo}/commits/${ref}?page=${page}&limit=${limit}`
  );
}

export function getCommitDetail(
  owner: string,
  repo: string,
  ref: string,
  sha: string
) {
  return get<ApiResponse<CommitDetail>>(
    `/api/repos/${owner}/${repo}/commits/${ref}/sha/${sha}`
  );
}
