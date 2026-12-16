import { Box } from '@mui/material';
import type { FileData } from '@/features/files/providers/fileProvider/fileContext';
import FileDownloadButton from '../../../fileActions/FileDownloadButton';
import FileViewerNavigation from './fileViewerNavigation';

const FileViewerToolbar = ({ file }: { file: FileData }) => (
    <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, px: 1 }}>
        <Box sx={{ flex: 1 }} />
        <FileViewerNavigation file={file} />
        <Box sx={{ flex: 1, display: 'flex', justifyContent: 'flex-end' }}>
            <FileDownloadButton file={file} />
        </Box>
    </Box>
);

export default FileViewerToolbar;
