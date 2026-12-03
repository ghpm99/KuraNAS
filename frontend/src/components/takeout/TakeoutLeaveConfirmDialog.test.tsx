import { act, fireEvent, screen, waitFor } from '@testing-library/react';
import { renderWithoutBackendInDataRouter } from '@/shared/test/renderWithoutBackend';
import TakeoutLeaveConfirmDialog from './TakeoutLeaveConfirmDialog';
import useConfirmTakeoutNavigationWhileUploading from './useConfirmTakeoutNavigationWhileUploading';

const GuardedScreen = ({ isBusy }: { isBusy: boolean }) => {
    const blocker = useConfirmTakeoutNavigationWhileUploading(isBusy);
    return (
        <TakeoutLeaveConfirmDialog
            isOpen={blocker.state === 'blocked'}
            onStay={() => blocker.reset?.()}
            onLeave={() => blocker.proceed?.()}
        />
    );
};

const renderGuardedScreen = (isBusy: boolean) =>
    renderWithoutBackendInDataRouter(
        [
            { path: '/takeout', element: <GuardedScreen isBusy={isBusy} /> },
            { path: '/other', element: <div>other page</div> },
        ],
        ['/takeout']
    );

const navigateTo = async (router: { navigate: (to: string) => Promise<void> }, to: string) => {
    await act(async () => {
        await router.navigate(to);
    });
};

describe('TakeoutLeaveConfirmDialog', () => {
    it('stays closed by default without any backend', () => {
        renderGuardedScreen(false);

        expect(screen.queryByText('TAKEOUT_LEAVE_CONFIRM_TITLE')).not.toBeInTheDocument();
    });

    it('opens when navigating to another path while busy', async () => {
        const { router } = renderGuardedScreen(true);

        await navigateTo(router, '/other');

        expect(screen.getByText('TAKEOUT_LEAVE_CONFIRM_TITLE')).toBeInTheDocument();
        expect(screen.getByText('TAKEOUT_LEAVE_CONFIRM_MESSAGE')).toBeInTheDocument();
        expect(router.state.location.pathname).toBe('/takeout');
    });

    it('keeps the location when the user chooses to stay', async () => {
        const { router } = renderGuardedScreen(true);
        await navigateTo(router, '/other');

        fireEvent.click(screen.getByRole('button', { name: 'TAKEOUT_LEAVE_CONFIRM_STAY' }));

        expect(router.state.location.pathname).toBe('/takeout');
        await waitFor(() =>
            expect(screen.queryByText('TAKEOUT_LEAVE_CONFIRM_TITLE')).not.toBeInTheDocument()
        );
    });

    it('navigates when the user chooses to leave', async () => {
        const { router } = renderGuardedScreen(true);
        await navigateTo(router, '/other');

        await act(async () => {
            fireEvent.click(screen.getByRole('button', { name: 'TAKEOUT_LEAVE_CONFIRM_LEAVE' }));
        });

        expect(router.state.location.pathname).toBe('/other');
        expect(screen.getByText('other page')).toBeInTheDocument();
    });

    it('navigates without asking when not busy', async () => {
        const { router } = renderGuardedScreen(false);

        await navigateTo(router, '/other');

        expect(router.state.location.pathname).toBe('/other');
        expect(screen.queryByText('TAKEOUT_LEAVE_CONFIRM_TITLE')).not.toBeInTheDocument();
    });

    it('does not block a search change on the same path while busy', async () => {
        const { router } = renderGuardedScreen(true);

        await navigateTo(router, '/takeout?tab=history#top');

        expect(router.state.location.search).toBe('?tab=history');
        expect(screen.queryByText('TAKEOUT_LEAVE_CONFIRM_TITLE')).not.toBeInTheDocument();
    });
});
