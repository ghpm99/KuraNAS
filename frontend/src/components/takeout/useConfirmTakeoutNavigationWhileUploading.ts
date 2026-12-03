import { useBlocker, type Blocker } from 'react-router-dom';

export const useConfirmTakeoutNavigationWhileUploading = (isBusy: boolean): Blocker =>
    useBlocker(
        ({ currentLocation, nextLocation }) =>
            isBusy && currentLocation.pathname !== nextLocation.pathname
    );

export default useConfirmTakeoutNavigationWhileUploading;
