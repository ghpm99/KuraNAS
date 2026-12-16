import { Link } from 'react-router-dom';
import useI18n from '@/components/i18n/provider/i18nContext';
import HighlightedText from '@/components/search/HighlightedText';
import { formatDocumentSnippet } from '@/shared/utils/formatDocumentSnippet';
import { useFormatSize } from '@/shared/hooks/useFormatSize';
import { useFormatRelativeDate } from '@/shared/hooks/useFormatRelativeDate';
import type { DocumentSearchResult } from '@/service/documents';
import DocumentFormatIcon from './DocumentFormatIcon';
import DocumentMenuButton from './DocumentMenuButton';
import DocumentSelectionCheckbox from './DocumentSelectionCheckbox';
import DocumentStarButton from './DocumentStarButton';
import type { DocumentItemInteraction } from './documentItemInteraction';
import styles from './DocumentsSearchResults.module.css';

type DocumentsSearchResultsProps = {
    query: string;
    results: DocumentSearchResult[];
    buildResultHref: (fileId: number, page?: number) => string;
    getInteraction?: (result: DocumentSearchResult) => DocumentItemInteraction;
};

const DocumentsSearchResults = ({
    query,
    results,
    buildResultHref,
    getInteraction,
}: DocumentsSearchResultsProps) => {
    const { t } = useI18n();
    const formatSize = useFormatSize();
    const formatRelativeDate = useFormatRelativeDate();

    return (
        <ul className={styles.list} aria-label={t('DOCUMENTS_SEARCH_RESULTS')}>
            {results.map((result) => {
                const snippetText = formatDocumentSnippet(result.snippet);
                const pageNumber = result.page ?? undefined;
                const detailsText = [
                    result.parent_path,
                    formatSize(result.size ?? 0),
                    formatRelativeDate(result.updated_at),
                ]
                    .filter(Boolean)
                    .join(' · ');
                const interaction = getInteraction?.(result);

                return (
                    <li
                        key={result.file_id}
                        className={interaction?.isSelected ? styles.itemSelected : styles.item}
                        onContextMenu={interaction?.onContextMenu}
                    >
                        {interaction ? (
                            <DocumentSelectionCheckbox
                                documentName={result.name}
                                isSelected={interaction.isSelected}
                                onToggle={interaction.onToggleSelection}
                            />
                        ) : null}
                        <Link
                            to={buildResultHref(result.file_id, pageNumber)}
                            className={styles.result}
                        >
                            <span className={styles.icon}>
                                <DocumentFormatIcon format={result.format ?? ''} size={18} />
                            </span>
                            <span className={styles.body}>
                                <span className={styles.name}>
                                    <HighlightedText text={result.name} query={query} />
                                </span>
                                {snippetText ? (
                                    <span className={styles.snippet}>
                                        <HighlightedText text={snippetText} query={query} />
                                    </span>
                                ) : null}
                                <span className={styles.meta}>{detailsText}</span>
                            </span>
                            {pageNumber !== undefined ? (
                                <span className={styles.page}>
                                    {t('DOCUMENTS_SEARCH_PAGE', { page: String(pageNumber) })}
                                </span>
                            ) : null}
                        </Link>
                        {interaction ? (
                            <>
                                <DocumentStarButton
                                    documentName={result.name}
                                    isStarred={Boolean(result.starred)}
                                    onToggle={interaction.onToggleStar}
                                />
                                <DocumentMenuButton
                                    documentName={result.name}
                                    onOpen={interaction.onOpenMenu}
                                />
                            </>
                        ) : null}
                    </li>
                );
            })}
        </ul>
    );
};

export default DocumentsSearchResults;
