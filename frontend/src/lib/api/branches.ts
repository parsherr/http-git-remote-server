import { get } from "./client";
import type { ApiResponse } from "@/types/api";
import type { BranchInfo } from "@/types/git";

export function getBranches(owner: string, repo: string) {
  return get<ApiResponse<{ branches: BranchInfo[] }>>(
    `/api/repos/${owner}/${repo}/branches`
  );
}
