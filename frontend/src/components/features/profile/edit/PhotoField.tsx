import { ChangeEvent, useEffect, useState } from "react";
import { Avatar, FieldError, Icon, Spinner } from "@/components/common";
import { photoProblem } from "./formSchema";

interface Props {
  currentUrl?: string;
  initials: string;
  name: string;
  file: File | null;
  uploading: boolean;
  onSelect: (file: File | null) => void;
}

/** Click the photo to choose a new one; it is uploaded when the form is saved. */
export function PhotoField({
  currentUrl,
  initials,
  name,
  file,
  uploading,
  onSelect,
}: Props) {
  const [error, setError] = useState<string | null>(null);
  const [preview, setPreview] = useState<string>();

  useEffect(() => {
    if (!file) return setPreview(undefined);
    const url = URL.createObjectURL(file);
    setPreview(url);
    return () => URL.revokeObjectURL(url);
  }, [file]);

  const pick = (e: ChangeEvent<HTMLInputElement>) => {
    const chosen = e.target.files?.[0];
    e.target.value = ""; // allow picking the same file again
    if (!chosen) return;
    const problem = photoProblem(chosen);
    setError(problem);
    onSelect(problem ? null : chosen);
  };

  return (
    <div className="flex flex-wrap items-center gap-gutter-lg">
      <label className="relative group cursor-pointer rounded-full focus-within:ring-2 focus-within:ring-light-primary focus-within:ring-offset-2 shrink-0">
        <Avatar
          src={preview ?? currentUrl}
          initials={initials}
          name={name}
          className="w-24 h-24 text-headline-lg"
        />
        <span className="absolute bottom-0 right-0 w-7 h-7 rounded-full bg-light-primary text-light-on-primary border-2 border-light-surface-container-lowest flex items-center justify-center">
          <Icon name="photo_camera" className="text-[15px]" />
        </span>
        <input
          type="file"
          accept="image/jpeg,image/png,image/webp"
          className="sr-only"
          aria-label="Change profile photo"
          onChange={pick}
        />
      </label>

      <div className="flex-1 flex flex-col gap-gutter-xs min-w-[220px]">
        <p className="font-title text-title-md text-light-on-surface">
          Profile photo
        </p>
        <p className="font-body text-body-sm text-light-on-surface-variant">
          Click the photo to upload. JPG, PNG or WebP, max 5 MB.
        </p>
        {file && !uploading && (
          <p className="font-body text-body-sm text-light-on-surface">
            Selected: {file.name} (not saved yet)
          </p>
        )}
        {uploading && (
          <p
            role="status"
            className="flex items-center gap-gutter-xs font-body text-body-sm text-light-on-surface-variant"
          >
            <Spinner /> Uploading photo...
          </p>
        )}
        {error && <FieldError id="photo-error">{error}</FieldError>}
      </div>
    </div>
  );
}
