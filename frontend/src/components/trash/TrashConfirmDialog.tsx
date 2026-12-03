import ConfirmDialog from '@/components/confirmDialog/ConfirmDialog';

type TrashConfirmDialogProps = {
    isOpen: boolean;
    title: string;
    message: string;
    onCancel: () => void;
    onConfirm: () => void;
};

const TrashConfirmDialog = ({
    isOpen,
    title,
    message,
    onCancel,
    onConfirm,
}: TrashConfirmDialogProps) => (
    <ConfirmDialog
        isOpen={isOpen}
        title={title}
        message={message}
        confirmLabel={title}
        isDestructive
        onCancel={onCancel}
        onConfirm={onConfirm}
    />
);

export default TrashConfirmDialog;
