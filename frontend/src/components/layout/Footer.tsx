export default function Footer() {
  return (
    <footer className="border-t border-[var(--color-border)] mt-auto">
      <div className="mx-auto max-w-7xl px-4 sm:px-6 py-6 flex flex-col sm:flex-row items-center justify-between gap-4">
        <p className="text-xs text-[var(--color-text-muted)]">
          © {new Date().getFullYear()} SetScript. Built with ❤️
        </p>
        <div className="flex items-center gap-4">
          <a
            href="https://github.com/setscript"
            target="_blank"
            rel="noopener noreferrer"
            className="text-xs text-[var(--color-text-muted)] hover:text-[var(--color-text-secondary)] transition-colors"
          >
            GitHub
          </a>
          <span className="text-[var(--color-text-muted)]">·</span>
          <span className="text-xs text-[var(--color-text-muted)]">v0.1.0</span>
        </div>
      </div>
    </footer>
  );
}
