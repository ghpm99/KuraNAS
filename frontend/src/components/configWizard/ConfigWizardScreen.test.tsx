import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import ConfigWizardScreen from './ConfigWizardScreen';
import { EnvConfig } from '@/service/configuration';
import {
    getEnvConfig,
    testEnvDatabase,
    testEnvPath,
    updateEnvConfig,
} from '@/service/configuration';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, variables?: Record<string, string>) =>
            key === 'ENV_REVIEW_CHANGE' && variables
                ? `${variables.label}: ${variables.oldValue} -> ${variables.newValue}`
                : key,
    }),
}));

jest.mock('@/service/configuration', () => ({
    getEnvConfig: jest.fn(),
    updateEnvConfig: jest.fn(),
    testEnvDatabase: jest.fn(),
    testEnvPath: jest.fn(),
}));

const mockedGetEnvConfig = getEnvConfig as jest.Mock;
const mockedUpdateEnvConfig = updateEnvConfig as jest.Mock;
const mockedTestEnvDatabase = testEnvDatabase as jest.Mock;
const mockedTestEnvPath = testEnvPath as jest.Mock;

const sampleConfig: EnvConfig = {
    restart_required: false,
    fields: [
        { key: 'LANGUAGE', group: 'general', kind: 'string', value: 'pt-BR', configured: true, dangerous: false },
        { key: 'ENABLE_WORKERS', group: 'general', kind: 'bool', value: 'false', configured: true, dangerous: false },
        { key: 'ENTRY_POINT', group: 'general', kind: 'string', value: '/data', configured: true, dangerous: false },
        { key: 'LOG_MAX_SIZE_MB', group: 'general', kind: 'int', value: '50', configured: true, dangerous: false },
        { key: 'DB_HOST', group: 'database', kind: 'string', value: 'localhost', configured: true, dangerous: true },
        { key: 'DB_PASSWORD', group: 'database', kind: 'secret', value: '', configured: true, dangerous: true },
        { key: 'ALLOWED_ORIGINS', group: 'access', kind: 'string', value: 'http://localhost', configured: true, dangerous: true },
        { key: 'EMAIL_TOKEN_KEY', group: 'email', kind: 'secret', value: '', configured: false, dangerous: true },
        { key: 'AI_OPENAI_API_KEY', group: 'ai', kind: 'secret', value: '', configured: false, dangerous: false },
        { key: 'WORKER_MAX_CONCURRENT_JOBS', group: 'workers', kind: 'int', value: '4', configured: true, dangerous: false },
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

const clickNext = (times: number) => {
    for (let i = 0; i < times; i += 1) {
        fireEvent.click(screen.getByRole('button', { name: 'ENV_NEXT' }));
    }
};

describe('components/configWizard/ConfigWizardScreen', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('explains the loopback-only restriction verbatim without a retry button', async () => {
        mockedGetEnvConfig.mockRejectedValue({
            response: { status: 403, data: { error: 'only-from-server', reason: 'loopback_only' } },
        });

        renderWizard();

        expect(await screen.findByText('only-from-server')).toBeInTheDocument();
        expect(screen.getByText('ENV_WIZARD_LOOPBACK_HELP')).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'ENV_WIZARD_RETRY' })).not.toBeInTheDocument();
        expect(screen.getByRole('link', { name: 'SETTINGS' })).toHaveAttribute('href', '/settings');
    });

    it('shows the unreachable message with retry when there is no response', async () => {
        mockedGetEnvConfig.mockRejectedValueOnce(new Error('Network Error'));
        mockedGetEnvConfig.mockResolvedValue(sampleConfig);

        renderWizard();

        expect(await screen.findByText('ENV_WIZARD_SERVER_UNREACHABLE')).toBeInTheDocument();
        expect(screen.queryByText('ENV_WIZARD_LOOPBACK_HELP')).not.toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'ENV_WIZARD_RETRY' }));

        await waitFor(() => {
            expect(screen.getByLabelText('ENV_FIELD_LANGUAGE')).toBeInTheDocument();
        });
        expect(mockedGetEnvConfig).toHaveBeenCalledTimes(2);
    });

    it('shows the server message with retry for other HTTP errors', async () => {
        mockedGetEnvConfig.mockRejectedValue({
            response: { status: 403, data: { error: 'ip-blocked', ip: '10.0.0.2' } },
        });

        renderWizard();

        expect(await screen.findByText('ip-blocked')).toBeInTheDocument();
        expect(screen.queryByText('ENV_WIZARD_LOOPBACK_HELP')).not.toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'ENV_WIZARD_RETRY' })).toBeInTheDocument();
        expect(screen.getByRole('link', { name: 'SETTINGS' })).toBeInTheDocument();
    });

    it('falls back to the generic load error when the server sends no message', async () => {
        mockedGetEnvConfig.mockRejectedValue({ response: { status: 500, data: {} } });

        renderWizard();

        expect(await screen.findByText('ENV_WIZARD_LOAD_ERROR')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'ENV_WIZARD_RETRY' })).toBeInTheDocument();
    });

    it('renders the first step fields and edits a value', async () => {
        mockedGetEnvConfig.mockResolvedValue(sampleConfig);

        renderWizard();

        await waitFor(() => {
            expect(screen.getByLabelText('ENV_FIELD_LANGUAGE')).toBeInTheDocument();
        });

        fireEvent.change(screen.getByLabelText('ENV_FIELD_LANGUAGE'), {
            target: { value: 'en-US' },
        });
        expect(screen.getByLabelText('ENV_FIELD_LANGUAGE')).toHaveValue('en-US');

        const workersSwitch = screen.getByLabelText('ENV_FIELD_ENABLE_WORKERS');
        fireEvent.click(workersSwitch);
        expect(workersSwitch).toBeChecked();
        fireEvent.click(workersSwitch);
        expect(workersSwitch).not.toBeChecked();
    });

    it('runs a path test on the general step', async () => {
        mockedGetEnvConfig.mockResolvedValue(sampleConfig);
        mockedTestEnvPath.mockResolvedValue({ ok: true, message: 'path-ok' });

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_ENTRY_POINT'));

        fireEvent.click(screen.getByRole('button', { name: 'ENV_TEST_PATH_BUTTON' }));

        await waitFor(() => {
            expect(screen.getByText('path-ok')).toBeInTheDocument();
        });
        expect(mockedTestEnvPath).toHaveBeenCalledWith({ path: '/data' });
    });

    it('runs a database test on the database step', async () => {
        mockedGetEnvConfig.mockResolvedValue(sampleConfig);
        mockedTestEnvDatabase.mockResolvedValue({ ok: false, message: 'db-failed' });

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_LANGUAGE'));

        clickNext(1);
        fireEvent.click(screen.getByRole('button', { name: 'ENV_TEST_DB_BUTTON' }));

        await waitFor(() => {
            expect(screen.getByText('db-failed')).toBeInTheDocument();
        });
        expect(mockedTestEnvDatabase).toHaveBeenCalledWith({
            host: 'localhost',
            port: '',
            user: '',
            name: '',
            password: '',
        });
    });

    it('generates an email token key', async () => {
        mockedGetEnvConfig.mockResolvedValue(sampleConfig);

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_LANGUAGE'));

        clickNext(3);
        const tokenInput = screen.getByLabelText('ENV_FIELD_EMAIL_TOKEN_KEY');
        fireEvent.change(tokenInput, { target: { value: 'typed-secret' } });
        expect(tokenInput).toHaveValue('typed-secret');

        fireEvent.click(screen.getByRole('button', { name: 'ENV_GENERATE_TOKEN_KEY' }));

        expect(screen.getByLabelText('ENV_FIELD_EMAIL_TOKEN_KEY')).not.toHaveValue('typed-secret');
        expect(screen.getByText('ENV_TOKEN_KEY_WARNING')).toBeInTheDocument();
    });

    it('masks secret changes in the review list and requires confirmation before saving a dangerous change', async () => {
        mockedGetEnvConfig.mockResolvedValue(sampleConfig);
        mockedUpdateEnvConfig.mockResolvedValue({ ...sampleConfig, restart_required: true });

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_LANGUAGE'));

        clickNext(1);
        fireEvent.change(screen.getByLabelText('ENV_FIELD_DB_HOST'), {
            target: { value: 'db.internal' },
        });
        fireEvent.change(screen.getByLabelText('ENV_FIELD_DB_PASSWORD'), {
            target: { value: 'new-secret' },
        });

        clickNext(5);

        expect(
            screen.getByText(
                'ENV_FIELD_DB_PASSWORD: ENV_REVIEW_SECRET_CONFIGURED -> ENV_REVIEW_SECRET_CHANGED'
            )
        ).toBeInTheDocument();
        expect(screen.queryByText(/new-secret/)).not.toBeInTheDocument();

        const saveButton = screen.getByRole('button', { name: 'ENV_SAVE' });
        expect(saveButton).toBeDisabled();

        fireEvent.click(screen.getByLabelText('ENV_CONFIRM_DANGEROUS'));
        expect(saveButton).toBeEnabled();

        fireEvent.click(saveButton);
        await waitFor(() => {
            expect(mockedUpdateEnvConfig).toHaveBeenCalledWith({
                changes: { DB_HOST: 'db.internal', DB_PASSWORD: 'new-secret' },
                confirmed: true,
            });
        });
    });

    it('shows an empty review and a disabled save with no changes', async () => {
        mockedGetEnvConfig.mockResolvedValue(sampleConfig);

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_LANGUAGE'));

        clickNext(6);

        expect(screen.getByText('ENV_REVIEW_NO_CHANGES')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'ENV_SAVE' })).toBeDisabled();

        fireEvent.click(screen.getByRole('button', { name: 'ENV_BACK' }));
        expect(screen.getByLabelText('ENV_FIELD_WORKER_MAX_CONCURRENT_JOBS')).toBeInTheDocument();
    });

    it('lists changed plain fields as old to new, secrets without value, and skips unchanged fields', async () => {
        mockedGetEnvConfig.mockResolvedValue(sampleConfig);

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_LANGUAGE'));

        fireEvent.change(screen.getByLabelText('ENV_FIELD_LOG_MAX_SIZE_MB'), {
            target: { value: '80' },
        });
        clickNext(4);
        fireEvent.change(screen.getByLabelText('ENV_FIELD_AI_OPENAI_API_KEY'), {
            target: { value: 'typed-secret' },
        });
        clickNext(2);

        expect(screen.getByText('ENV_FIELD_LOG_MAX_SIZE_MB: 50 -> 80')).toBeInTheDocument();
        expect(
            screen.getByText(
                'ENV_FIELD_AI_OPENAI_API_KEY: ENV_REVIEW_SECRET_NOT_CONFIGURED -> ENV_REVIEW_SECRET_CONFIGURED'
            )
        ).toBeInTheDocument();
        expect(screen.queryByText(/typed-secret/)).not.toBeInTheDocument();
        expect(screen.queryByText(/ENV_FIELD_LANGUAGE/)).not.toBeInTheDocument();
    });

    it('shows the after-restart hint on the field steps', async () => {
        mockedGetEnvConfig.mockResolvedValue(sampleConfig);

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_LANGUAGE'));

        expect(screen.getByText('ENV_TAKES_EFFECT_AFTER_RESTART')).toBeInTheDocument();
        clickNext(1);
        expect(screen.getByText('ENV_TAKES_EFFECT_AFTER_RESTART')).toBeInTheDocument();
    });

    const saveLogMaxSizeChange = async () => {
        mockedGetEnvConfig.mockResolvedValue(sampleConfig);
        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_LANGUAGE'));
        fireEvent.change(screen.getByLabelText('ENV_FIELD_LOG_MAX_SIZE_MB'), {
            target: { value: '80' },
        });
        clickNext(6);
        fireEvent.click(screen.getByRole('button', { name: 'ENV_SAVE' }));
    };

    it('shows the backup path, copies it and explains how to restart after saving', async () => {
        const backupPath = '/srv/kuranas/.env.bak';
        mockedUpdateEnvConfig.mockResolvedValue({
            ...sampleConfig,
            restart_required: true,
            backup_path: backupPath,
        });
        const writeText = jest.fn().mockResolvedValue(undefined);
        Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });

        await saveLogMaxSizeChange();

        expect(await screen.findByText(backupPath)).toBeInTheDocument();
        expect(screen.getByText('ENV_RESTART_HOW_WINDOWS')).toBeInTheDocument();
        expect(screen.getByText('ENV_RESTART_HOW_LINUX')).toBeInTheDocument();
        expect(screen.queryByText('ENV_SAVED_NO_BACKUP')).not.toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'ENV_BACKUP_PATH_COPY' }));

        await waitFor(() => expect(writeText).toHaveBeenCalledWith(backupPath));
        expect(await screen.findByText('ENV_BACKUP_PATH_COPIED')).toBeInTheDocument();
    });

    it('says there was no previous file when the save returns no backup path', async () => {
        mockedUpdateEnvConfig.mockResolvedValue({ ...sampleConfig, restart_required: true });

        await saveLogMaxSizeChange();

        expect(await screen.findByText('ENV_SAVED_NO_BACKUP')).toBeInTheDocument();
        expect(screen.queryByText('ENV_SAVED_BACKUP_PATH')).not.toBeInTheDocument();
        expect(screen.getByText('ENV_RESTART_HOW_WINDOWS')).toBeInTheDocument();
    });

    const configWithDatabasePort: EnvConfig = {
        ...sampleConfig,
        fields: [
            ...sampleConfig.fields,
            { key: 'DB_PORT', group: 'database', kind: 'string', value: '5432', configured: true, dangerous: true },
        ],
    };

    it('blocks Next and shows the message under the field when the database port is out of range', async () => {
        mockedGetEnvConfig.mockResolvedValue(configWithDatabasePort);

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_LANGUAGE'));
        clickNext(1);

        const portInput = screen.getByLabelText('ENV_FIELD_DB_PORT');
        fireEvent.change(portInput, { target: { value: '99999' } });

        expect(portInput).toHaveAttribute('aria-invalid', 'true');
        expect(screen.getByText('ERROR_ENV_PORT_OUT_OF_RANGE')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'ENV_NEXT' })).toBeDisabled();
    });

    it('blocks Next when a required field is cleared and allows it once filled', async () => {
        mockedGetEnvConfig.mockResolvedValue(sampleConfig);

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_ENTRY_POINT'));

        fireEvent.change(screen.getByLabelText('ENV_FIELD_ENTRY_POINT'), { target: { value: '' } });
        expect(screen.getByText('ENV_VALIDATION_REQUIRED')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'ENV_NEXT' })).toBeDisabled();

        fireEvent.change(screen.getByLabelText('ENV_FIELD_ENTRY_POINT'), { target: { value: '/data' } });
        expect(screen.getByRole('button', { name: 'ENV_NEXT' })).toBeEnabled();
    });

    it('allows Next with valid values on every step', async () => {
        mockedGetEnvConfig.mockResolvedValue(configWithDatabasePort);

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_LANGUAGE'));

        expect(screen.getByRole('button', { name: 'ENV_NEXT' })).toBeEnabled();
        clickNext(1);
        expect(screen.getByRole('button', { name: 'ENV_NEXT' })).toBeEnabled();
    });

    it('blocks Next with an invalid allowed origin and an invalid email token key', async () => {
        mockedGetEnvConfig.mockResolvedValue(sampleConfig);

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_LANGUAGE'));
        clickNext(2);

        fireEvent.change(screen.getByLabelText('ENV_FIELD_ALLOWED_ORIGINS'), {
            target: { value: 'ftp://host' },
        });
        expect(screen.getByText('ERROR_ENV_ORIGINS_INVALID_SCHEME')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'ENV_NEXT' })).toBeDisabled();

        fireEvent.change(screen.getByLabelText('ENV_FIELD_ALLOWED_ORIGINS'), { target: { value: '*' } });
        clickNext(1);
        fireEvent.change(screen.getByLabelText('ENV_FIELD_EMAIL_TOKEN_KEY'), {
            target: { value: 'short' },
        });
        expect(screen.getByText('ERROR_ENV_TOKEN_KEY_INVALID')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'ENV_NEXT' })).toBeDisabled();
    });

    it('shows the successful database test message next to the button using the step values', async () => {
        mockedGetEnvConfig.mockResolvedValue(configWithDatabasePort);
        mockedTestEnvDatabase.mockResolvedValue({ ok: true, message: 'db-connected' });

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_LANGUAGE'));
        clickNext(1);
        fireEvent.click(screen.getByRole('button', { name: 'ENV_TEST_DB_BUTTON' }));

        expect(await screen.findByText('db-connected')).toBeInTheDocument();
        expect(screen.queryByText('ENV_DB_TEST_FAILED_WARNING')).not.toBeInTheDocument();
        expect(mockedTestEnvDatabase).toHaveBeenCalledWith(
            expect.objectContaining({ host: 'localhost', port: '5432' })
        );
    });

    it('warns without blocking Next when the last database test failed', async () => {
        mockedGetEnvConfig.mockResolvedValue(configWithDatabasePort);
        mockedTestEnvDatabase.mockResolvedValue({ ok: false, message: 'db-refused' });

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_LANGUAGE'));
        clickNext(1);
        fireEvent.click(screen.getByRole('button', { name: 'ENV_TEST_DB_BUTTON' }));

        expect(await screen.findByText('db-refused')).toBeInTheDocument();
        expect(screen.getByText('ENV_DB_TEST_FAILED_WARNING')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'ENV_NEXT' })).toBeEnabled();
    });

    it('shows a visible failure when the database test request itself fails', async () => {
        mockedGetEnvConfig.mockResolvedValue(configWithDatabasePort);
        mockedTestEnvDatabase.mockRejectedValue(new Error('Network Error'));

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_LANGUAGE'));
        clickNext(1);
        fireEvent.click(screen.getByRole('button', { name: 'ENV_TEST_DB_BUTTON' }));

        expect(await screen.findByText('ENV_TEST_REQUEST_FAILED')).toBeInTheDocument();
    });

    it('shows the path test failure under the tested field', async () => {
        mockedGetEnvConfig.mockResolvedValue(sampleConfig);
        mockedTestEnvPath.mockResolvedValue({ ok: false, message: 'path-missing' });

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_ENTRY_POINT'));
        fireEvent.change(screen.getByLabelText('ENV_FIELD_ENTRY_POINT'), {
            target: { value: '/nowhere' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'ENV_TEST_PATH_BUTTON' }));

        expect(await screen.findByText('path-missing')).toBeInTheDocument();
        expect(mockedTestEnvPath).toHaveBeenCalledWith({ path: '/nowhere' });
    });

    it('jumps to the step of the rejected field and shows the server message under it', async () => {
        mockedGetEnvConfig.mockResolvedValue(configWithDatabasePort);
        mockedUpdateEnvConfig.mockRejectedValue({
            response: { status: 400, data: { error: 'porta-invalida-no-servidor', field: 'DB_PORT' } },
        });

        renderWizard();
        await waitFor(() => screen.getByLabelText('ENV_FIELD_LANGUAGE'));
        clickNext(1);
        fireEvent.change(screen.getByLabelText('ENV_FIELD_DB_PORT'), { target: { value: '5433' } });
        clickNext(5);
        fireEvent.click(screen.getByLabelText('ENV_CONFIRM_DANGEROUS'));
        fireEvent.click(screen.getByRole('button', { name: 'ENV_SAVE' }));

        await waitFor(() => {
            expect(screen.getByLabelText('ENV_FIELD_DB_PORT')).toBeInTheDocument();
        });
        expect(screen.getAllByText('porta-invalida-no-servidor').length).toBeGreaterThan(0);
        expect(screen.getByLabelText('ENV_FIELD_DB_PORT')).toHaveAttribute('aria-invalid', 'true');
        expect(screen.getByRole('button', { name: 'ENV_NEXT' })).toBeDisabled();

        fireEvent.change(screen.getByLabelText('ENV_FIELD_DB_PORT'), { target: { value: '5434' } });
        expect(screen.getByRole('button', { name: 'ENV_NEXT' })).toBeEnabled();
    });

    it('shows the restart banner when a write is pending', async () => {
        mockedGetEnvConfig.mockResolvedValue({ ...sampleConfig, restart_required: true });

        renderWizard();

        await waitFor(() => {
            expect(screen.getByText('ENV_RESTART_REQUIRED')).toBeInTheDocument();
        });
    });
});
