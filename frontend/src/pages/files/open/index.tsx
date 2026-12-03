import { buildFilesUrl } from '@/app/routes';
import NotFoundPage from '@/pages/notFound';
import { getFileLocation } from '@/service/files';
import CircularProgress from '@mui/material/CircularProgress';
import { useQuery } from '@tanstack/react-query';
import { Navigate, useParams } from 'react-router-dom';

const OpenFileRedirectPage = () => {
    const { fileId } = useParams<{ fileId: string }>();
    const numericFileId = Number(fileId);
    const isValidFileId = Number.isInteger(numericFileId) && numericFileId > 0;

    const { data: location, isPending } = useQuery({
        queryKey: ['files', 'location', numericFileId],
        queryFn: () => getFileLocation(numericFileId),
        enabled: isValidFileId,
        retry: false,
    });

    if (!isValidFileId) return <NotFoundPage />;
    if (isPending) return <CircularProgress />;
    if (!location?.logical_path) return <NotFoundPage />;

    return <Navigate replace to={buildFilesUrl(location.logical_path)} />;
};

export default OpenFileRedirectPage;
