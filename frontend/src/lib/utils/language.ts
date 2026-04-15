const EXTENSION_MAP: Record<string, string> = {
  ts: "typescript",
  tsx: "typescript",
  js: "javascript",
  jsx: "javascript",
  py: "python",
  go: "go",
  rs: "rust",
  rb: "ruby",
  java: "java",
  kt: "kotlin",
  swift: "swift",
  c: "c",
  cpp: "cpp",
  h: "c",
  hpp: "cpp",
  cs: "csharp",
  php: "php",
  html: "html",
  css: "css",
  scss: "scss",
  less: "less",
  json: "json",
  yaml: "yaml",
  yml: "yaml",
  xml: "xml",
  sql: "sql",
  sh: "bash",
  bash: "bash",
  zsh: "bash",
  fish: "bash",
  ps1: "powershell",
  md: "markdown",
  markdown: "markdown",
  dockerfile: "dockerfile",
  makefile: "makefile",
  toml: "toml",
  ini: "ini",
  cfg: "ini",
  env: "bash",
  gitignore: "bash",
  lua: "lua",
  dart: "dart",
  r: "r",
  ex: "elixir",
  exs: "elixir",
  erl: "erlang",
  hs: "haskell",
  scala: "scala",
  clj: "clojure",
  vim: "vim",
  graphql: "graphql",
  proto: "protobuf",
  tf: "hcl",
  vue: "html",
  svelte: "html",
};

export function getLanguageFromPath(path: string): string {
  const filename = path.split("/").pop() || "";
  const lower = filename.toLowerCase();

  // Special filenames
  if (lower === "dockerfile") return "dockerfile";
  if (lower === "makefile") return "makefile";
  if (lower.startsWith(".env")) return "bash";
  if (lower === ".gitignore") return "bash";

  const ext = lower.split(".").pop() || "";
  return EXTENSION_MAP[ext] || "plaintext";
}
