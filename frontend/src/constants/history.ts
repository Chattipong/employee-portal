/** How each field recorded in the change history is shown. */
export const HISTORY_FIELDS: Record<string, { label: string; icon: string }> = {
  email: { label: "Email", icon: "mail" },
  mobile_phone: { label: "Mobile phone", icon: "call" },
  address: { label: "Address", icon: "location_on" },
  photo_url: { label: "Profile photo", icon: "photo_camera" },
  skills: { label: "Skills", icon: "sell" },
  department: { label: "Department", icon: "apartment" },
  position: { label: "Position", icon: "work" },
};
