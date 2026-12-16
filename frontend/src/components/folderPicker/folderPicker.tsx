import { useCallback, useEffect, useRef, useState } from 'react';
import {
    Box,
    Button,
    CircularProgress,
    Dialog,
    DialogActions,
    DialogContent,
    DialogTitle,
    List,
    ListItemButton,
    ListItemIcon,
    ListItemText,
    TextField,
    Typography,
} from '@mui/material';
import { Folder } from 'lucide-react';
import { getFilesTree } from '@/service/files';
import { FileData } from '@/features/files/providers/fileProvider/fileContext';
import { FileType } from '@/utils';
import useI18n from '@/components/i18n/provider/i18nContext';
import ListFeedback from '@/components/listFeedback/ListFeedback';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';

export type FolderPickerResult = {
    folderId?: number;
    path?: string;
};

export type FolderPickerMode = 'move' | 'copy' | 'upload';

const confirmLabelKeys: Record<FolderPickerMode, string> = {
    move: 'FOLDER_PICKER_MOVE_HERE',
    copy: 'FOLDER_PICKER_COPY_HERE',
    upload: 'FOLDER_PICKER_UPLOAD_HERE',
};

type FolderPickerProps = {
    open: boolean;
    mode?: FolderPickerMode;
    onClose: () => void;
    onSelect: (result: FolderPickerResult) => void;
};

type FolderEntry = {
    id: number;
    name: string;
    path: string;
};

type PageFailure = {
    page: number;
    message?: string;
};

const folderPageSize = 50;

const FolderPicker = ({ open, mode = 'move', onClose, onSelect }: FolderPickerProps) => {
    const { t } = useI18n();
    const [folders, setFolders] = useState<FolderEntry[]>([]);
    const [loading, setLoading] = useState(false);
    const [breadcrumbs, setBreadcrumbs] = useState<FolderEntry[]>([]);
    const [pathInput, setPathInput] = useState('');
    const [selectedFolder, setSelectedFolder] = useState<FolderEntry | null>(null);

    const [hasNextPage, setHasNextPage] = useState(false);
    const [isFetchingNextPage, setIsFetchingNextPage] = useState(false);
    const [pageFailure, setPageFailure] = useState<PageFailure | null>(null);
    const loadedPageRef = useRef(1);
    const currentFolderIdRef = useRef<number | undefined>(undefined);

    const requestFolderPage = useCallback(async (folderId: number | undefined, page: number) => {
        const response = await getFilesTree({
            page,
            pageSize: folderPageSize,
            fileParent: folderId,
            category: 'all',
        });
        const folderEntries = response.items
            .filter((file: FileData) => file.type === FileType.Directory)
            .map((file: FileData) => ({ id: file.id, name: file.name, path: file.path }));
        return { folderEntries, hasNext: Boolean(response.pagination?.has_next) };
    }, []);

    const fetchFolders = useCallback(
        async (folderId?: number) => {
            currentFolderIdRef.current = folderId;
            loadedPageRef.current = 1;
            setLoading(true);
            setHasNextPage(false);
            setPageFailure(null);
            try {
                const { folderEntries, hasNext } = await requestFolderPage(folderId, 1);
                setFolders(folderEntries);
                setHasNextPage(hasNext);
            } catch (error) {
                setFolders([]);
                setPageFailure({ page: 1, message: extractBackendErrorMessage(error) });
            } finally {
                setLoading(false);
            }
        },
        [requestFolderPage]
    );

    const fetchNextFolderPage = useCallback(async () => {
        const folderId = currentFolderIdRef.current;
        const nextPage = loadedPageRef.current + 1;
        setIsFetchingNextPage(true);
        setPageFailure(null);
        try {
            const { folderEntries, hasNext } = await requestFolderPage(folderId, nextPage);
            if (currentFolderIdRef.current !== folderId) return;
            loadedPageRef.current = nextPage;
            setFolders((currentFolders) => [...currentFolders, ...folderEntries]);
            setHasNextPage(hasNext);
        } catch (error) {
            if (currentFolderIdRef.current === folderId) {
                setPageFailure({ page: nextPage, message: extractBackendErrorMessage(error) });
            }
        } finally {
            setIsFetchingNextPage(false);
        }
    }, [requestFolderPage]);

    const retryFailedPage = () => {
        if (pageFailure?.page === 1) {
            fetchFolders(currentFolderIdRef.current);
            return;
        }
        fetchNextFolderPage();
    };

    useEffect(() => {
        if (open) {
            setBreadcrumbs([]);
            setPathInput('');
            setSelectedFolder(null);
            fetchFolders(undefined);
        }
    }, [open, fetchFolders]);

    const navigateInto = (folder: FolderEntry) => {
        setBreadcrumbs((prev) => [...prev, folder]);
        setPathInput(folder.path);
        setSelectedFolder(folder);
        fetchFolders(folder.id);
    };

    const navigateToBreadcrumb = (index: number) => {
        if (index < 0) {
            setBreadcrumbs([]);
            setPathInput('');
            setSelectedFolder(null);
            fetchFolders(undefined);
        } else {
            const target = breadcrumbs[index]!;
            setBreadcrumbs((prev) => prev.slice(0, index + 1));
            setPathInput(target.path);
            setSelectedFolder(target);
            fetchFolders(target.id);
        }
    };

    const handleConfirm = () => {
        const trimmedInput = pathInput.trim();
        if (selectedFolder && selectedFolder.path === trimmedInput) {
            onSelect({ folderId: selectedFolder.id });
        } else if (trimmedInput) {
            onSelect({ path: trimmedInput });
        } else {
            onSelect({});
        }
    };

    const handlePathInputChange = (value: string) => {
        setPathInput(value);
        if (selectedFolder && selectedFolder.path !== value.trim()) {
            setSelectedFolder(null);
        }
    };

    return (
        <Dialog open={open} onClose={onClose} maxWidth="sm" fullWidth>
            <DialogTitle>{t('SELECT_DESTINATION')}</DialogTitle>
            <DialogContent>
                <Box sx={{ display: 'flex', gap: 0.5, flexWrap: 'wrap', mb: 1, mt: 1 }}>
                    <Typography
                        variant="body2"
                        sx={{
                            cursor: 'pointer',
                            fontWeight: breadcrumbs.length === 0 ? 'bold' : 'normal',
                            '&:hover': { textDecoration: 'underline' },
                        }}
                        onClick={() => navigateToBreadcrumb(-1)}
                    >
                        {t('ROOT_FOLDER')}
                    </Typography>
                    {breadcrumbs.map((crumb, i) => (
                        <Box
                            key={crumb.id}
                            sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}
                        >
                            <Typography
                                variant="body2"
                                sx={{
                                    color: 'text.secondary',
                                }}
                            >
                                /
                            </Typography>
                            <Typography
                                variant="body2"
                                sx={{
                                    cursor: 'pointer',
                                    fontWeight: i === breadcrumbs.length - 1 ? 'bold' : 'normal',
                                    '&:hover': { textDecoration: 'underline' },
                                }}
                                onClick={() => navigateToBreadcrumb(i)}
                            >
                                {crumb.name}
                            </Typography>
                        </Box>
                    ))}
                </Box>
                <Box
                    sx={{
                        minHeight: 200,
                        maxHeight: 300,
                        overflowY: 'auto',
                        border: 1,
                        borderColor: 'divider',
                        borderRadius: 1,
                        mb: 2,
                    }}
                >
                    {loading ? (
                        <Box sx={{ display: 'flex', justifyContent: 'center', p: 3 }}>
                            <CircularProgress size={24} />
                        </Box>
                    ) : (
                        <ListFeedback
                            isEmpty={folders.length === 0}
                            isError={pageFailure !== null}
                            isNextPageError={pageFailure !== null && pageFailure.page > 1}
                            errorTitle={t('FOLDER_PICKER_LOAD_ERROR')}
                            errorMessage={pageFailure?.message}
                            onRetry={retryFailedPage}
                            hasNextPage={hasNextPage}
                            isFetchingNextPage={isFetchingNextPage}
                            onLoadMore={fetchNextFolderPage}
                            emptyState={
                                <Typography
                                    variant="body2"
                                    sx={{
                                        color: 'text.secondary',
                                        p: 2,
                                        textAlign: 'center',
                                    }}
                                >
                                    {t('EMPTY_FILE_LIST')}
                                </Typography>
                            }
                        >
                            <List dense disablePadding>
                                {folders.map((folder) => (
                                    <ListItemButton
                                        key={folder.id}
                                        selected={selectedFolder?.id === folder.id}
                                        onClick={() => navigateInto(folder)}
                                        sx={{ borderRadius: 1 }}
                                    >
                                        <ListItemIcon sx={{ minWidth: 32 }}>
                                            <Folder size={16} />
                                        </ListItemIcon>
                                        <ListItemText
                                            primary={folder.name}
                                            slotProps={{
                                                primary: { variant: 'body2' },
                                            }}
                                        />
                                    </ListItemButton>
                                ))}
                            </List>
                        </ListFeedback>
                    )}
                </Box>
                <TextField
                    fullWidth
                    size="small"
                    label={t('PATH')}
                    value={pathInput}
                    onChange={(e) => handlePathInputChange(e.target.value)}
                />
            </DialogContent>
            <DialogActions>
                <Button onClick={onClose}>{t('ACTION_CANCEL')}</Button>
                <Button onClick={handleConfirm} variant="contained">
                    {t(confirmLabelKeys[mode])}
                </Button>
            </DialogActions>
        </Dialog>
    );
};

export default FolderPicker;
