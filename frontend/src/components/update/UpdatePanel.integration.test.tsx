import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import UpdatePanel from './UpdatePanel';
import { apiBase } from '@/service';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), post: jest.fn() },
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; post: jest.Mock };

const availableStatus = {
    current_version: '2.4.0',
    latest_version: '2.5.0',
    update_available: true,
    release_url: 'https://example.test/releases/2.5.0',
    release_date: '2026-06-01',
    release_notes: 'notas',
    asset_name: 'kuranas.exe',
    asset_size: 1024,
};

const upToDateStatus = { ...availableStatus, latest_version: '2.4.0', update_available: false };

const renderPanel = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <UpdatePanel />
        </QueryClientProvider>
    );
};

const openConfirmation = async () => {
    fireEvent.click(await screen.findByRole('button', { name: 'ABOUT_UPDATE_APPLY' }));
    return screen.findByRole('dialog');
};

describe('components/update/UpdatePanel', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockedApi.get.mockResolvedValue({ data: availableStatus });
        mockedApi.post.mockResolvedValue({ data: { message: 'Atualizado.' } });
    });

    it('shows the up to date state without an update button', async () => {
        mockedApi.get.mockResolvedValue({ data: upToDateStatus });
        renderPanel();

        expect(await screen.findByText('UPDATE_PANEL_UP_TO_DATE')).toBeInTheDocument();
        expect(
            screen.queryByRole('button', { name: 'ABOUT_UPDATE_APPLY' })
        ).not.toBeInTheDocument();
        expect(screen.queryByRole('link')).not.toBeInTheDocument();
    });

    it('shows the available version with a release notes link opening in a new tab', async () => {
        renderPanel();

        expect(await screen.findByText('UPDATE_PANEL_AVAILABLE')).toBeInTheDocument();
        const notesLink = screen.getByRole('link', { name: 'UPDATE_PANEL_RELEASE_NOTES_LINK' });
        expect(notesLink).toHaveAttribute('href', availableStatus.release_url);
        expect(notesLink).toHaveAttribute('target', '_blank');
        expect(notesLink).toHaveAttribute('rel', expect.stringContaining('noopener'));
    });

    it('omits the release notes link when the server sends no release url', async () => {
        mockedApi.get.mockResolvedValue({ data: { ...availableStatus, release_url: '' } });
        renderPanel();

        await screen.findByText('UPDATE_PANEL_AVAILABLE');
        expect(screen.queryByRole('link')).not.toBeInTheDocument();
    });

    it('shows the server message on a failed check and refetches on retry', async () => {
        mockedApi.get.mockRejectedValueOnce({
            response: { status: 500, data: { error: 'GitHub fora do ar.' } },
        });
        renderPanel();

        expect(await screen.findByText('GitHub fora do ar.')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'TRY_AGAIN' }));

        expect(await screen.findByText('UPDATE_PANEL_AVAILABLE')).toBeInTheDocument();
        expect(mockedApi.get).toHaveBeenCalledTimes(2);
    });

    it('falls back to the generic message when the check fails without a server message', async () => {
        mockedApi.get.mockRejectedValue(new Error('network'));
        renderPanel();

        expect(await screen.findByText('ERROR_UPDATE_STATUS')).toBeInTheDocument();
    });

    it('warns about the downtime in the confirmation and does nothing on cancel', async () => {
        renderPanel();

        const dialog = await openConfirmation();
        expect(dialog).toHaveTextContent('UPDATE_PANEL_CONFIRM_BODY');
        fireEvent.click(screen.getByRole('button', { name: 'ACTION_CANCEL' }));

        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
        expect(mockedApi.post).not.toHaveBeenCalled();
    });

    it('issues POST /update/apply only after confirming', async () => {
        renderPanel();

        await openConfirmation();
        expect(mockedApi.post).not.toHaveBeenCalled();
        fireEvent.click(screen.getByRole('button', { name: 'UPDATE_PANEL_CONFIRM_ACTION' }));

        await waitFor(() => expect(mockedApi.post).toHaveBeenCalledWith('/update/apply'));
    });

    it('shows progress while the apply request is pending', async () => {
        mockedApi.post.mockReturnValue(new Promise(() => undefined));
        renderPanel();

        await openConfirmation();
        fireEvent.click(screen.getByRole('button', { name: 'UPDATE_PANEL_CONFIRM_ACTION' }));

        expect(await screen.findByText('UPDATE_PANEL_PROGRESS')).toBeInTheDocument();
        expect(await screen.findByRole('progressbar')).toBeInTheDocument();
        expect(await screen.findByRole('button', { name: 'ABOUT_UPDATE_APPLY' })).toBeDisabled();
    });

    it('shows the server success message when the server restarts on its own', async () => {
        mockedApi.post.mockResolvedValue({
            data: { message: 'Reiniciando...', restart_required: false },
        });
        renderPanel();

        await openConfirmation();
        fireEvent.click(screen.getByRole('button', { name: 'UPDATE_PANEL_CONFIRM_ACTION' }));

        expect(await screen.findByTestId('update-success')).toHaveTextContent('Reiniciando...');
        expect(screen.queryByTestId('update-restart-notice')).not.toBeInTheDocument();
    });

    it('keeps a persistent notice when the server says a restart is required', async () => {
        const restartMessage = 'Reinicie o serviço do KuraNAS para começar a usar a nova versão.';
        mockedApi.post.mockResolvedValue({
            data: { message: restartMessage, restart_required: true },
        });
        renderPanel();

        await openConfirmation();
        fireEvent.click(screen.getByRole('button', { name: 'UPDATE_PANEL_CONFIRM_ACTION' }));

        expect(await screen.findByTestId('update-restart-notice')).toHaveTextContent(
            restartMessage
        );
        expect(screen.queryByTestId('update-success')).not.toBeInTheDocument();
    });

    it('falls back to the generic success message when the server sends none', async () => {
        mockedApi.post.mockResolvedValue({ data: undefined });
        renderPanel();

        await openConfirmation();
        fireEvent.click(screen.getByRole('button', { name: 'UPDATE_PANEL_CONFIRM_ACTION' }));

        expect(await screen.findByTestId('update-success')).toHaveTextContent('UPDATE_APPLIED');
    });

    it.each([
        [409, 'O pacote não confere com o checksum publicado.'],
        [500, 'Não foi possível aplicar: falta espaço em disco.'],
    ])(
        'shows the server message verbatim on a %i and allows trying again',
        async (status, message) => {
            mockedApi.post.mockRejectedValueOnce({
                response: { status, data: { error: message } },
            });
            renderPanel();

            await openConfirmation();
            fireEvent.click(screen.getByRole('button', { name: 'UPDATE_PANEL_CONFIRM_ACTION' }));

            expect(await screen.findByTestId('update-failure')).toHaveTextContent(message);
            expect(screen.queryByText('ERROR_UPDATE_APPLY')).not.toBeInTheDocument();

            fireEvent.click(await screen.findByRole('button', { name: 'TRY_AGAIN' }));
            fireEvent.click(
                await screen.findByRole('button', { name: 'UPDATE_PANEL_CONFIRM_ACTION' })
            );

            await waitFor(() => expect(mockedApi.post).toHaveBeenCalledTimes(2));
            expect(await screen.findByTestId('update-success')).toBeInTheDocument();
        }
    );

    it('falls back to the generic failure message when the server sends none', async () => {
        mockedApi.post.mockRejectedValue(new Error('network'));
        renderPanel();

        await openConfirmation();
        fireEvent.click(screen.getByRole('button', { name: 'UPDATE_PANEL_CONFIRM_ACTION' }));

        expect(await screen.findByTestId('update-failure')).toHaveTextContent('ERROR_UPDATE_APPLY');
    });
});
