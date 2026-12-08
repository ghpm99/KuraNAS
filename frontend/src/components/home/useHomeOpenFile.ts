import { appRoutes } from '@/app/routes';
import useMediaOpener from '@/components/hooks/useMediaOpener/useMediaOpener';
import { useNavigate } from 'react-router-dom';

type OpenableFile = Parameters<ReturnType<typeof useMediaOpener>['openMediaItem']>[0] & {
    path: string;
};

const useHomeOpenFile = () => {
    const navigate = useNavigate();
    const { openMediaItem } = useMediaOpener();

    return (file: OpenableFile) => {
        if (openMediaItem(file)) {
            return;
        }
        navigate({
            pathname: appRoutes.files,
            search: `?path=${encodeURIComponent(file.path)}`,
        });
    };
};

export default useHomeOpenFile;
