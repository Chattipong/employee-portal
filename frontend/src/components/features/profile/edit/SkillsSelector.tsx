import { useState } from "react";
import clsx from "clsx";
import { Icon, TextField } from "@/components/common";
import { ICatalogItem } from "@/interface/IProfile";
import { FormSection } from "./FormSection";
import { MAX_SKILLS } from "@/constants/profile";

interface Props {
  catalog?: ICatalogItem[];
  loading: boolean;
  failed: boolean;
  selected: string[];
  onChange: (ids: string[]) => void;
}

export function SkillsSelector({
  catalog,
  loading,
  failed,
  selected,
  onChange,
}: Props) {
  const [query, setQuery] = useState("");
  const shown = (catalog ?? []).filter((s) =>
    s.name.toLowerCase().includes(query.trim().toLowerCase()),
  );

  // ids not listed in the catalog (deactivated skills) stay selected untouched
  const toggle = (id: string) => {
    if (selected.includes(id)) onChange(selected.filter((x) => x !== id));
    else if (selected.length < MAX_SKILLS) onChange([...selected, id]);
  };

  return (
    <FormSection
      title="Skills"
      description={`Select up to ${MAX_SKILLS} skills from the organization catalog`}
      aside={
        <span className="font-mono text-mono-sm text-light-on-surface-variant tabular-nums">
          {selected.length} / {MAX_SKILLS} selected
        </span>
      }
    >
      {loading && (
        <p className="font-body text-body-sm text-light-on-surface-variant">
          Loading skills...
        </p>
      )}
      {failed && (
        <p role="alert" className="font-body text-body-sm text-light-error">
          Skills are temporarily unavailable. You can still save your other
          changes.
        </p>
      )}
      {catalog && (
        <>
          <div className="max-w-sm">
            <TextField
              type="search"
              aria-label="Filter skills"
              placeholder="Filter skills..."
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              // Enter filters here; it must not submit the profile form
              onKeyDown={(e) => e.key === "Enter" && e.preventDefault()}
              startAdornment={<Icon name="search" className="text-[18px]" />}
            />
          </div>
          <div
            className="flex flex-wrap gap-gutter-sm"
            role="group"
            aria-label="Available skills"
          >
            {shown.map((skill) => {
              const active = selected.includes(skill.id);
              return (
                <button
                  key={skill.id}
                  type="button"
                  aria-pressed={active}
                  onClick={() => toggle(skill.id)}
                  className={clsx(
                    "inline-flex items-center gap-gutter-xs px-3 py-1.5 rounded-full border font-label text-label-md",
                    "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary",
                    active
                      ? "border-light-primary bg-light-secondary-container text-light-on-secondary-container"
                      : "border-light-outline-variant bg-light-surface-container-lowest text-light-on-surface hover:bg-light-surface-container",
                  )}
                >
                  {active && <Icon name="check" className="text-[16px]" />}
                  <span>{skill.name}</span>
                </button>
              );
            })}
          </div>
        </>
      )}
    </FormSection>
  );
}
