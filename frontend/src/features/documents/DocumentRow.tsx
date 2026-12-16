import useI18n from '@/components/i18n/provider/i18nContext';
import { useFormatSize } from '@/shared/hooks/useFormatSize';
import { useFormatRelativeDate } from '@/shared/hooks/useFormatRelativeDate';
import type { DocumentListItem } from '@/service/documents';
import DocumentName from './DocumentName';
import DocumentIndexStateBadge from './DocumentIndexStateBadge';
import DocumentFormatIcon from './DocumentFormatIcon';
import DocumentMenuButton from './DocumentMenuButton';
import DocumentSelectionCheckbox from './DocumentSelectionCheckbox';
import DocumentStarButton from './DocumentStarButton';
import type { DocumentItemInteraction } from './documentItemInteraction';
import styles from './DocumentRow.module.css';

type DocumentRowProps = {
    document: DocumentListItem;
    interaction?: DocumentItemInteraction;
    href?: string;
};

const DocumentRow = ({ document, interaction, href }: DocumentRowProps) => {
    const { t } = useI18n();
    const formatSize = useFormatSize();
    const formatRelativeDate = useFormatRelativeDate();
    const rowClassName = interaction?.isSelected
        ? `${styles.row} ${styles.rowSelected}`
        : styles.row;

    return (
        <li className={rowClassName} onContextMenu={interaction?.onContextMenu}>
            <span className={styles.select}>
                {interaction ? (
                    <DocumentSelectionCheckbox
                        documentName={document.name}
                        isSelected={interaction.isSelected}
                        onToggle={interaction.onToggleSelection}
                    />
                ) : null}
            </span>
            <span className={styles.icon}>
                <DocumentFormatIcon format={document.format} />
            </span>
            <span className={styles.nameCell}>
                <DocumentName name={document.name} className={styles.name} href={href} />
                <DocumentIndexStateBadge indexState={document.index_state} />
            </span>
            <span className={styles.folder} title={document.parent_path}>
                {document.parent_path}
            </span>
            <span className={styles.size}>{formatSize(document.size)}</span>
            <span className={styles.modified}>{formatRelativeDate(document.modified_at)}</span>
            <span className={styles.actions}>
                {interaction ? (
                    <>
                        <DocumentStarButton
                            documentName={document.name}
                            isStarred={document.starred}
                            onToggle={interaction.onToggleStar}
                        />
                        <DocumentMenuButton
                            documentName={document.name}
                            onOpen={interaction.onOpenMenu}
                        />
                    </>
                ) : document.starred ? (
                    <span className={styles.star} role="img" aria-label={t('DOCUMENTS_STARRED')}>
                        ★
                    </span>
                ) : null}
            </span>
        </li>
    );
};

export default DocumentRow;
