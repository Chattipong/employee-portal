import { useMemo } from "react";
import { toFormValues } from "@/components/features/profile/edit/formSchema";
import { useProfile } from "./useProfile";

/** The saved profile, and the same data shaped as the edit form's default values. */
export function useInitProfileForm() {
  const query = useProfile();
  // memoised: the form resets whenever this object changes
  const formValues = useMemo(() => (query.data ? toFormValues(query.data) : undefined), [query.data]);
  return { ...query, profile: query.data, formValues };
}
