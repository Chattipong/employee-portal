import { toast } from "react-toastify";
import { Button, Modal, SecondaryButton } from "@/components/common";
import { CATALOG_TABS, CatalogKind } from "@/constants/catalog";
import { useDeleteCatalogItem } from "@/hooks/admin/useManageCatalog";
import { ICatalogItem } from "@/interface/IProfile";
import { getApiErrorMessage } from "@/utils/axios";

interface Props {
  kind: CatalogKind;
  item: ICatalogItem;
  onClose: () => void;
}

/** Deleting cannot be undone, so it is always confirmed. */
export function DeleteCatalogDialog({ kind, item, onClose }: Props) {
  const { singular } = CATALOG_TABS[kind];
  const remove = useDeleteCatalogItem(kind);

  const confirm = () =>
    remove.mutate(item.id, {
      onSuccess: () => {
        toast.success(`Deleted ${singular} success`);
        onClose();
      },
      onError: (err) => toast.error(getApiErrorMessage(err) ?? `Could not delete the ${singular}, please try again`),
    });

  return (
    <Modal title={`Delete ${singular}`} onClose={onClose}>
      <p className="font-body text-body-md text-light-on-surface">
        Delete “{item.name}” permanently? Profiles that use it will no longer show it. To keep it on those profiles,
        deactivate it instead.
      </p>
      <footer className="flex items-center justify-end gap-gutter-sm pt-gutter-md">
        <SecondaryButton onClick={onClose}>Cancel</SecondaryButton>
        <Button onClick={confirm} loading={remove.isPending} loadingText="Deleting...">
          Delete
        </Button>
      </footer>
    </Modal>
  );
}
