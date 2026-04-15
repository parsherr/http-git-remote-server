export interface Repository {
  id: string;
  owner_id: string;
  owner: string;
  name: string;
  description: string;
  is_private: boolean;
  default_branch: string;
  clone_url: string;
  is_empty: boolean;
  star_count: number;
  created_at: string;
  updated_at: string;
}

export interface CreateRepoRequest {
  name: string;
  description: string;
  is_private: boolean;
}
