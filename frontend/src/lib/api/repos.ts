import { get, post, del } from "./client";
import type { ApiResponse, PaginatedResponse } from "@/types/api";
import type { Repository, CreateRepoRequest } from "@/types/repo";

export function createRepo(data: CreateRepoRequest) {
  return post<ApiResponse<Repository>>("/api/repos", data);
}

export function getRepo(owner: string, repo: string) {
  return get<ApiResponse<Repository>>(`/api/repos/${owner}/${repo}`);
}

export function listRepos(username: string, page = 1, limit = 20) {
  return get<PaginatedResponse<Repository[]>>(
    `/api/users/${username}/repos?page=${page}&limit=${limit}`
  );
}

export function deleteRepo(owner: string, repo: string) {
  return del<void>(`/api/repos/${owner}/${repo}`);
}
