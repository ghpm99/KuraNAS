import { buildImageFolderUrl } from '@/app/routes';
import { useTakeoutDestinationFoldersQuery } from '@/components/takeout/useTakeoutDestinationFolders';
import CircularProgress from '@mui/material/CircularProgress';
import { Navigate } from 'react-router-dom';

const TakeoutImportedPhotosRedirectPage = () => {
    const { folders, isResolving } = useTakeoutDestinationFoldersQuery();

    if (isResolving) return <CircularProgress />;

    return <Navigate replace to={buildImageFolderUrl(folders.imagesFolder)} />;
};

export default TakeoutImportedPhotosRedirectPage;
