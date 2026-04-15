"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { createRepo } from "@/lib/api/repos";
import { useAuth } from "@/contexts/AuthContext";
import AuthGuard from "@/components/auth/AuthGuard";
import Input from "@/components/ui/Input";
import Button from "@/components/ui/Button";

export default function NewRepoPage() {
  return (
    <AuthGuard>
      <NewRepoForm />
    </AuthGuard>
  );
}

function NewRepoForm() {
  const { user } = useAuth();
  const router = useRouter();
  const [formData, setFormData] = useState({
    name: "",
    description: "",
    is_private: false,
  });
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setLoading(true);

    try {
      const res = await createRepo(formData);
      if (res.data) {
        router.push(`/${res.data.owner}/${res.data.name}`);
      }
    } catch (err: unknown) {
      const message =
        err instanceof Error ? err.message : "Failed to create repository";
      setError(message);
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="mx-auto max-w-2xl px-4 sm:px-6 py-8">
      <h1 className="text-2xl font-bold mb-2">Create a new repository</h1>
      <p className="text-[var(--color-text-muted)] mb-8">
        A repository contains all project files, including the revision history.
      </p>

      <form
        onSubmit={handleSubmit}
        className="p-6 rounded-xl border border-[var(--color-border)] bg-[var(--color-surface)] space-y-6"
      >
        {error && (
          <div className="p-3 rounded-lg bg-red-500/10 border border-red-500/20 text-sm text-red-400">
            {error}
          </div>
        )}

        <div>
          <label className="block text-sm font-medium text-[var(--color-text-secondary)] mb-1.5">
            Owner / Name
          </label>
          <div className="flex items-center gap-2">
            <span className="px-3 py-2.5 rounded-lg bg-[var(--color-bg)] border border-[var(--color-border)] text-sm text-[var(--color-text-muted)]">
              {user?.username}
            </span>
            <span className="text-[var(--color-text-muted)] text-lg">/</span>
            <input
              className="flex-1 px-3.5 py-2.5 rounded-lg bg-[var(--color-bg)] border border-[var(--color-border)] text-[var(--color-text)] placeholder-[var(--color-text-muted)] focus:outline-none focus:ring-2 focus:ring-emerald-500/40 focus:border-emerald-500/50 transition-all text-sm"
              placeholder="my-project"
              value={formData.name}
              onChange={(e) =>
                setFormData({ ...formData, name: e.target.value.toLowerCase().replace(/[^a-z0-9-]/g, "") })
              }
              required
              autoFocus
            />
          </div>
        </div>

        <Input
          id="description"
          label="Description (optional)"
          placeholder="A short description of your repository"
          value={formData.description}
          onChange={(e) =>
            setFormData({ ...formData, description: e.target.value })
          }
        />

        <div className="space-y-3">
          <label className="block text-sm font-medium text-[var(--color-text-secondary)]">
            Visibility
          </label>
          <label className="flex items-start gap-3 p-3 rounded-lg border border-[var(--color-border)] cursor-pointer hover:bg-[var(--color-surface-hover)] transition-colors has-[:checked]:border-emerald-500/40 has-[:checked]:bg-emerald-500/5">
            <input
              type="radio"
              name="visibility"
              checked={!formData.is_private}
              onChange={() => setFormData({ ...formData, is_private: false })}
              className="mt-0.5 accent-emerald-500"
            />
            <div>
              <p className="text-sm font-medium text-[var(--color-text)]">Public</p>
              <p className="text-xs text-[var(--color-text-muted)]">Anyone can see this repository.</p>
            </div>
          </label>
          <label className="flex items-start gap-3 p-3 rounded-lg border border-[var(--color-border)] cursor-pointer hover:bg-[var(--color-surface-hover)] transition-colors has-[:checked]:border-emerald-500/40 has-[:checked]:bg-emerald-500/5">
            <input
              type="radio"
              name="visibility"
              checked={formData.is_private}
              onChange={() => setFormData({ ...formData, is_private: true })}
              className="mt-0.5 accent-emerald-500"
            />
            <div>
              <p className="text-sm font-medium text-[var(--color-text)]">Private</p>
              <p className="text-xs text-[var(--color-text-muted)]">Only you can see this repository.</p>
            </div>
          </label>
        </div>

        <div className="border-t border-[var(--color-border)] pt-4">
          <Button type="submit" loading={loading} className="w-full">
            Create repository
          </Button>
        </div>
      </form>
    </div>
  );
}
