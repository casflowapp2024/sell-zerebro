import { Search, X } from "lucide-react";
import type { SectionProps } from "./types";

export function SearchSection({ search, setSearch }: SectionProps) {
  return (
    <section className="px-5 pt-4 pb-1">
      <div className="mx-auto max-w-md relative">
        <Search className="h-4 w-4 absolute left-4 top-1/2 -translate-y-1/2 text-neutral-400" />
        <input
          type="search"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="¿Qué se te antoja hoy?"
          className="w-full rounded-full bg-white pl-10 pr-10 py-3 text-sm text-neutral-800 shadow-sm outline-none"
        />
        {search && (
          <button
            type="button"
            onClick={() => setSearch("")}
            className="absolute right-3.5 top-1/2 -translate-y-1/2 text-neutral-400 hover:text-neutral-700 cursor-pointer"
          >
            <X className="h-4 w-4" />
          </button>
        )}
      </div>
    </section>
  );
}
