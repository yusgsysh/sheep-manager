import type { ReactNode } from "react";
import { Button, ErrorNotice, Modal } from "./ui";

export function ConfirmDialog({
  open,
  title,
  children,
  confirmText = "确认",
  destructive = false,
  loading = false,
  error,
  onConfirm,
  onClose,
}: {
  open: boolean;
  title: string;
  children: ReactNode;
  confirmText?: string;
  destructive?: boolean;
  loading?: boolean;
  error?: string;
  onConfirm: () => void;
  onClose: () => void;
}) {
  return (
    <Modal
      open={open}
      title={title}
      onClose={onClose}
      dismissible={!loading}
      footer={
        <>
          <Button variant="secondary" size="sm" onClick={onClose} disabled={loading}>
            取消
          </Button>
          <Button variant={destructive ? "danger" : "primary"} size="sm" loading={loading} onClick={onConfirm}>
            {confirmText}
          </Button>
        </>
      }
    >
      <div className="space-y-3 text-sm leading-6 text-stone-600">
        {children}
        <ErrorNotice message={error} />
      </div>
    </Modal>
  );
}
