import Link from "next/link";

export default function NotFound() {
  return (
    <div className="flex flex-col items-center justify-center min-h-[60vh] px-4 text-center">
      <h1 className="text-7xl font-bold bg-gradient-to-r from-emerald-400 to-cyan-400 bg-clip-text text-transparent">
        404
      </h1>
      <p className="text-lg text-[var(--color-text-muted)] mt-4">
        This page could not be found.
      </p>
      <Link
        href="/"
        className="mt-6 px-4 py-2 text-sm font-medium rounded-lg border border-[var(--color-border)] text-[var(--color-text-secondary)] hover:text-[var(--color-text)] hover:border-[var(--color-border-hover)] transition-colors"
      >
        Go home
      </Link>
    </div>
  );
}
