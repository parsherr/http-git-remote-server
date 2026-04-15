export interface TreeEntry {
  name: string;
  type: "blob" | "tree";
  size: number;
}

export interface BlobContent {
  name: string;
  path: string;
  size: number;
  content: string;
  is_binary: boolean;
  is_truncated: boolean;
  mime_type: string;
}

export interface CommitInfo {
  sha: string;
  short_sha: string;
  message: string;
  author_name: string;
  author_email: string;
  authored_at: string;
  parents: string[];
}

export interface CommitDetail extends CommitInfo {
  diff: DiffFile[];
}

export interface DiffFile {
  old_name: string;
  new_name: string;
  status: "added" | "deleted" | "modified" | "renamed";
  hunks: DiffHunk[];
}

export interface DiffHunk {
  header: string;
  lines: string;
}

export interface BranchInfo {
  name: string;
  sha: string;
  is_default: boolean;
}
