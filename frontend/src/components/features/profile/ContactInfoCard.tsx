import { Card } from "@/components/common";
import { Icon } from "@/components/common/icon/Icon";
import { IProfile } from "@/interface/IProfile";

function Row({ icon, label, value, hint, numeric }: { icon: string; label: string; value: string; hint?: string; numeric?: boolean }) {
  return (
    <div className="flex items-start gap-gutter-md">
      <div className="w-9 h-9 rounded bg-light-surface-container flex items-center justify-center text-light-on-surface-variant shrink-0">
        <Icon name={icon} className="text-[20px]" />
      </div>
      <div className="flex flex-col gap-0.5 min-w-0">
        <dt className="font-label text-label-md text-light-on-surface-variant">{label}</dt>
        {value ? (
          <dd className={`font-body text-body-md text-light-on-surface break-words ${numeric ? "tabular-nums" : ""}`}>{value}</dd>
        ) : (
          <dd className="font-body text-body-md text-light-on-surface-variant italic">Not provided</dd>
        )}
        {hint && <p className="font-body text-body-sm text-light-on-surface-variant">{hint}</p>}
      </div>
    </div>
  );
}

export function ContactInfoCard({ profile }: { profile: IProfile }) {
  return (
    <Card className="h-full p-gutter-lg flex flex-col gap-gutter-md">
      <header className="flex flex-col gap-gutter-xs border-b border-light-outline-variant/40 pb-gutter-sm">
        <h2 className="font-title text-title-lg text-light-on-surface">Contact info</h2>
        <p className="font-body text-body-sm text-light-on-surface-variant">Phone, email, and mailing address</p>
      </header>
      <dl className="flex flex-col gap-gutter-md">
        <Row icon="call" label="Mobile phone" value={profile.mobilePhone} numeric />
        <Row icon="mail" label="Email" value={profile.email} hint="Also the address you sign in with" />
        <Row icon="location_on" label="Address" value={profile.address} />
      </dl>
    </Card>
  );
}
