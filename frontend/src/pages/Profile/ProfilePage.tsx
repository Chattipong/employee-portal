import { useNavigate } from "react-router-dom";
import { PATH } from "@/config/path";
import { ContactInfoCard } from "@/components/features/profile/ContactInfoCard";
import { ProfileError } from "@/components/features/profile/ProfileError";
import { ProfileHeaderCard } from "@/components/features/profile/ProfileHeaderCard";
import { ProfileSkeleton } from "@/components/features/profile/ProfileSkeleton";
import { SkillsCard } from "@/components/features/profile/SkillsCard";
import { useDepartments, usePositions, useSkills } from "@/hooks/catalog/useCatalog";
import { useProfile } from "@/hooks/profile/useProfile";
import { getApiErrorMessage } from "@/utils/axios";

export default function ProfilePage() {
  const navigate = useNavigate();
  const profile = useProfile();
  const skills = useSkills();
  const departments = useDepartments();
  const positions = usePositions();

  if (profile.isPending) return <ProfileSkeleton />;
  if (profile.isError) return <ProfileError message={getApiErrorMessage(profile.error)} onRetry={() => void profile.refetch()} />;

  const p = profile.data;
  // department/position names are decoration: if the catalog is down, the card still renders without them
  const departmentName = departments.data?.find((d) => d.id === p.departmentId)?.name;
  const positionName = positions.data?.find((x) => x.id === p.positionId)?.name;

  return (
    <>
      <ProfileHeaderCard profile={p} departmentName={departmentName} positionName={positionName} onEdit={() => navigate(PATH.PROFILE_EDIT)} />
      <div className="grid grid-cols-1 md:grid-cols-2 gap-gutter-lg items-stretch">
        <ContactInfoCard profile={p} />
        <SkillsCard skillIds={p.skillIds} catalog={skills.data} catalogLoading={skills.isPending} catalogFailed={skills.isError} />
      </div>
    </>
  );
}
