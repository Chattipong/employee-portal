import { Avatar, Button, Card, Chip, Icon } from "@/components/common";
import { IProfile } from "@/interface/IProfile";
import { fullName, initialsOf } from "@/utils/format";

interface Props {
  profile: IProfile;
  departmentName?: string;
  positionName?: string;
  onEdit?: () => void;
}

export function ProfileHeaderCard({ profile, departmentName, positionName, onEdit }: Props) {
  const name = fullName(profile);
  return (
    <Card className="p-gutter-lg sm:p-gutter-xl flex flex-col items-center text-center sm:flex-row sm:text-left gap-gutter-md sm:gap-gutter-lg">
      <Avatar
        src={profile.photoUrl || undefined}
        initials={initialsOf(profile)}
        name={name}
        className="w-20 h-20 sm:w-24 sm:h-24 border-2 text-headline-md sm:text-headline-lg"
      />
      <div className="flex flex-col items-center sm:items-start gap-gutter-sm">
        <div className="flex items-center justify-center sm:justify-start gap-gutter-sm flex-wrap">
          <h1 className="font-headline text-headline-lg-mobile sm:text-headline-lg text-light-on-surface">{name}</h1>
          <span className="px-2.5 py-0.5 rounded-full bg-light-surface-container text-light-on-surface-variant font-mono text-mono-sm tabular-nums">
            {profile.employeeCode}
          </span>
        </div>
        <div className="flex flex-wrap items-center justify-center sm:justify-start gap-gutter-sm">
          {departmentName && <Chip icon="domain">{departmentName}</Chip>}
          {positionName && (
            <Chip icon="work" tone="accent">
              {positionName}
            </Chip>
          )}
        </div>
      </div>
      <Button onClick={onEdit} className="w-full sm:w-auto sm:ml-auto sm:self-center">
        <Icon name="edit" className="text-[18px]" />
        Edit profile
      </Button>
    </Card>
  );
}
