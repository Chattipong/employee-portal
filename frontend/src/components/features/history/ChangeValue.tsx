import clsx from "clsx";
import { Icon } from "@/components/common";
import { IHistoryItem } from "@/interface/IHistory";
import { splitSkills } from "./format";

const Arrow = () => (
  <>
    <Icon name="arrow_forward" className="text-[18px] text-light-on-surface-variant" />
    <span className="sr-only">changed to</span>
  </>
);

const NotSet = () => <span className="italic text-light-on-surface-variant">Not set</span>;

function Text({ value, old }: { value: string | null; old?: boolean }) {
  if (!value) return <NotSet />;
  return (
    <span className={clsx("break-all", old ? "text-light-on-surface-variant line-through" : "font-medium text-light-on-surface")}>
      {value}
    </span>
  );
}

function Skills({ value, old }: { value: string | null; old?: boolean }) {
  const skills = splitSkills(value);
  if (skills.length === 0) return <NotSet />;
  return (
    <span className="flex flex-wrap items-center gap-1.5">
      {skills.map((skill) => (
        <span
          key={skill}
          className={clsx(
            "px-2.5 py-0.5 rounded-full font-label text-label-sm",
            old
              ? "bg-light-surface-container text-light-on-surface-variant line-through"
              : "bg-light-secondary-container text-light-on-secondary-container",
          )}
        >
          {skill}
        </span>
      ))}
    </span>
  );
}

/** "before -> after", drawn to suit the kind of field. */
export function ChangeValue({ item }: { item: IHistoryItem }) {
  const { fieldName, oldValue, newValue } = item;
  return (
    <div className="flex flex-wrap items-center gap-gutter-sm font-body text-body-md">
      {fieldName === "skills" ? (
        <>
          <Skills value={oldValue} old />
          <Arrow />
          <Skills value={newValue} />
        </>
      ) : (
        <>
          <Text value={oldValue} old />
          <Arrow />
          <Text value={newValue} />
        </>
      )}
    </div>
  );
}
