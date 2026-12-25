import { Card, Chip, Icon } from "@/components/common";
import { ICatalogItem } from "@/interface/IProfile";

interface Props {
  skillIds: string[];
  /** Catalog skills, used to turn ids into names. */
  catalog?: ICatalogItem[];
  catalogLoading: boolean;
  catalogFailed: boolean;
}

export function SkillsCard({ skillIds, catalog, catalogLoading, catalogFailed }: Props) {
  const names = new Map((catalog ?? []).map((s) => [s.id, s.name]));
  // a skill that was deactivated in the catalog is no longer listed: skip it
  const skills = skillIds.flatMap((id) => (names.has(id) ? [{ id, name: names.get(id)! }] : []));

  let body;
  if (skillIds.length === 0) {
    body = <Empty text="No skills selected yet" />;
  } else if (catalogLoading) {
    body = (
      <div className="flex flex-wrap gap-gutter-sm" aria-busy="true" aria-label="Loading skills">
        {skillIds.map((id) => (
          <span key={id} className="h-7 w-20 rounded-full bg-light-surface-container-high animate-pulse" />
        ))}
      </div>
    );
  } else if (catalogFailed) {
    body = <Empty text="Skill names could not be loaded" />;
  } else if (skills.length === 0) {
    body = <Empty text="No skills selected yet" />;
  } else {
    body = (
      <ul className="flex flex-wrap gap-gutter-sm" aria-label="Skills">
        {skills.map((s) => (
          <li key={s.id}>
            <Chip tone="accent" className="py-1.5">
              {s.name}
            </Chip>
          </li>
        ))}
      </ul>
    );
  }

  return (
    <Card className="h-full p-gutter-lg flex flex-col gap-gutter-md">
      <header className="flex flex-col gap-gutter-xs border-b border-light-outline-variant/40 pb-gutter-sm">
        <h2 className="font-title text-title-lg text-light-on-surface">Skills</h2>
        <p className="font-body text-body-sm text-light-on-surface-variant">Technical capabilities listed on your profile</p>
      </header>
      {body}
    </Card>
  );
}

function Empty({ text }: { text: string }) {
  return (
    <div className="flex-1 flex flex-col items-center justify-center text-center py-gutter-lg gap-gutter-sm">
      <Icon name="sell" className="text-[28px] text-light-on-surface-variant" />
      <p className="font-body text-body-md text-light-on-surface-variant">{text}</p>
    </div>
  );
}
