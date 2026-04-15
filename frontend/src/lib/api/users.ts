import { get } from "./client";
import type { ApiResponse } from "@/types/api";
import type { User } from "@/types/user";

export function getProfile(username: string) {
  return get<ApiResponse<User>>(`/api/users/${username}`);
}
