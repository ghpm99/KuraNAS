import { appRoutes, buildFilesUrl } from '@/app/routes';
import { getFileLocation } from '@/service/files';
import { getIngestDownload } from '@/service/ingest';
import CircularProgress from '@mui/material/CircularProgress';
import { useQuery } from '@tanstack/react-query';
import { Navigate, useParams } from 'react-router-dom';

const resolveCompletedDownloadLocation = async (downloadId: number) => {
    const download = await getIngestDownload(downloadId);
    if (download.state !== 'completed' || !download.file_id) return null;
    return getFileLocation(download.file_id);
};

const OpenDownloadRedirectPage = () => {
    const { downloadId } = useParams<{ downloadId: string }>();
    const numericDownloadId = Number(downloadId);
    const isValidDownloadId = Number.isInteger(numericDownloadId) && numericDownloadId > 0;

    const { data: location, isPending } = useQuery({
        queryKey: ['ingest', 'download-location', numericDownloadId],
        queryFn: () => resolveCompletedDownloadLocation(numericDownloadId),
        enabled: isValidDownloadId,
        retry: false,
    });

    if (!isValidDownloadId) return <Navigate replace to={appRoutes.ingest} />;
    if (isPending) return <CircularProgress />;
    if (!location?.logical_path) return <Navigate replace to={appRoutes.ingest} />;

    return <Navigate replace to={buildFilesUrl(location.logical_path)} />;
};

export default OpenDownloadRedirectPage;
