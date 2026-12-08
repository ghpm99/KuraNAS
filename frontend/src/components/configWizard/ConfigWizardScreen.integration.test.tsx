import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import ConfigWizardScreen from './ConfigWizardScreen';
import { apiBase } from '@/service';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), put: jest.fn(), post: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; put: jest.Mock; post: jest.Mock };

const serverConfig = {
    restart_required: false,
    fields: [
        { key: 'LANGUAGE', group: 'general', kind: 'string', value: 'pt-BR', configured: true, dangerous: false },
        { key: 'ENTRY_POINT', group: 'general', kind: 'string', value: '/data', configured: true, dangerous: false },
        { key: 'DB_HOST', group: 'database', kind: 'string', value: 'localhost', configured: true, dangerous: true },
        { key: 'DB_PASSWORD', group: 'database', kind: 'secret', value: '', configured: true, dangerous: true },
    ],
};

const renderWizard = () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={queryClient}>
            <SnackbarProvider>
                <MemoryRouter>
                    <ConfigWizardScreen />
                </MemoryRouter>
            </SnackbarProvider>
        </QueryClientProvider>
    );
};

describe('components/configWizard/ConfigWizardScreen seam', () => {
    beforeEach(() => {
        jest.resetAllMocks();
        mockedApi.get.mockResolvedValue({ data: serverConfig });
    });

    it('loads the configuration with GET /configuration/env', async () => {
        renderWizard();

        await screen.findByLabelText('ENV_FIELD_LANGUAGE');

        expect(mockedApi.get).toHaveBeenCalledWith('/configuration/env');
    });

    it('the path test issues POST /configuration/env/test-path with the typed path', async () => {
        mockedApi.post.mockResolvedValue({ data: { ok: true, message: 'path-ok' } });
        renderWizard();
        const entryPointInput = await screen.findByLabelText('ENV_FIELD_ENTRY_POINT');

        fireEvent.change(entryPointInput, { target: { value: '/mnt/media' } });
        fireEvent.click(screen.getByRole('button', { name: 'ENV_TEST_PATH_BUTTON' }));

        expect(await screen.findByText('path-ok')).toBeInTheDocument();
        expect(mockedApi.post).toHaveBeenCalledTimes(1);
        expect(mockedApi.post).toHaveBeenCalledWith('/configuration/env/test-path', {
            path: '/mnt/media',
        });
    });

    it('the database test issues POST /configuration/env/test-db with the step values', async () => {
        mockedApi.post.mockResolvedValue({ data: { ok: false, message: 'db-failed' } });
        renderWizard();
        await screen.findByLabelText('ENV_FIELD_LANGUAGE');

        fireEvent.click(screen.getByRole('button', { name: 'ENV_NEXT' }));
        fireEvent.change(screen.getByLabelText('ENV_FIELD_DB_HOST'), {
            target: { value: 'db.internal' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'ENV_TEST_DB_BUTTON' }));

        expect(await screen.findByText('db-failed')).toBeInTheDocument();
        expect(mockedApi.post).toHaveBeenCalledTimes(1);
        expect(mockedApi.post).toHaveBeenCalledWith('/configuration/env/test-db', {
            host: 'db.internal',
            port: '',
            user: '',
            name: '',
            password: '',
        });
    });

    it('saving issues PUT /configuration/env with only the changed fields', async () => {
        mockedApi.put.mockResolvedValue({ data: { ...serverConfig, restart_required: true } });
        renderWizard();
        const languageInput = await screen.findByLabelText('ENV_FIELD_LANGUAGE');

        fireEvent.change(languageInput, { target: { value: 'en-US' } });
        for (let step = 0; step < 6; step += 1) {
            fireEvent.click(screen.getByRole('button', { name: 'ENV_NEXT' }));
        }
        fireEvent.click(screen.getByRole('button', { name: 'ENV_SAVE' }));

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
        expect(mockedApi.put).toHaveBeenCalledWith('/configuration/env', {
            changes: { LANGUAGE: 'en-US' },
            confirmed: false,
        });
    });
});
