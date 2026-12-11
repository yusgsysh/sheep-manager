import type { ReactNode } from "react";
import { Button, Modal } from "./ui";

export function ConfirmDialog({
  open,
  title,
  children,
  confirmText = "确认",
  destructive = false,
  loading = false,
  onConfirm,
  onClose,
}: {
  open: boolean;
  title: string;
  children: ReactNode;
  confirmText?: string;
  destructive?: boolean;
  loading?: boolean;
  onConfirm: () => void;
  onClose: () => void;
}) {
  return (
    <Modal
      open={open}
      title={title}
      onClose={onClose}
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
      <div className="text-sm leading-6 text-slate-700">{children}</div>
    </Modal>
  );
}
