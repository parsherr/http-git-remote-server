import { post } from "./client";
import type { ApiResponse } from "@/types/api";
import type { AuthResponse, LoginRequest, RegisterRequest } from "@/types/user";

export function login(data: LoginRequest) {
  return post<ApiResponse<AuthResponse>>("/api/auth/login", data);
}

export function register(data: RegisterRequest) {
  return post<ApiResponse<AuthResponse>>("/api/auth/register", data);
}
