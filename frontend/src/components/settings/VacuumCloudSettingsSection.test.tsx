import { act, fireEvent, screen, waitFor } from '@testing-library/react';
import { createServerFailure } from '@/features/vacuum/testSupport/createServerFailure';
import { renderWithVacuumProviders } from '@/features/vacuum/testSupport/renderWithVacuumProviders';
import {
    getVacuumCloudSettings,
    testVacuumCloudConnection,
    updateVacuumCloudSettings,
} from '@/service/vacuum';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VacuumCloudSettingsSection from './VacuumCloudSettingsSection';

jest.mock(
    '@/components/i18n/provider/i18nContext',
    () => require('@/features/vacuum/testSupport/interpolatingI18nMock').interpolatingI18nMock
);
jest.mock('@/service/vacuum', () => ({
    ...jest.requireActual('@/service/vacuum'),
    getVacuumCloudSettings: jest.fn(),
    updateVacuumCloudSettings: jest.fn(),
    testVacuumCloudConnection: jest.fn(),
}));

const mockedGetSettings = getVacuumCloudSettings as jest.Mock;
const mockedUpdateSettings = updateVacuumCloudSettings as jest.Mock;
const mockedTestCloud = testVacuumCloudConnection as jest.Mock;

const storedSettings = { access_id: 'abc123', region: 'eu', has_access_secret: true };

const accessIdField = () => screen.getByLabelText('VACUUM_CLOUD_SETTINGS_ACCESS_ID_LABEL');
const accessSecretField = () => screen.getByLabelText('VACUUM_CLOUD_SETTINGS_ACCESS_SECRET_LABEL');
const regionField = () =>
    screen.getByRole('combobox', { name: 'VACUUM_CLOUD_SETTINGS_REGION_LABEL' });
const debouncedSaveTimeoutMs = { timeout: 3000 };
const testButton = () => screen.getByRole('button', { name: 'VACUUM_CLOUD_SETTINGS_TEST' });

const renderLoadedSection = async (settings: unknown = storedSettings) => {
    mockedGetSettings.mockResolvedValue(settings);
    const rendered = renderWithVacuumProviders(<VacuumCloudSettingsSection />);
    await screen.findByLabelText('VACUUM_CLOUD_SETTINGS_ACCESS_ID_LABEL');
    return rendered;
};

describe('VacuumCloudSettingsSection', () => {
    beforeEach(() => {
        jest.resetAllMocks();
        mockedGetSettings.mockRejectedValue(new Error('backend absent'));
    });

    it('mounts without a backend', () => {
        expect(() => renderWithoutBackend(<VacuumCloudSettingsSection />)).not.toThrow();
    });

    it('renders empty fields for a partial payload', async () => {
        await renderLoadedSection({});

        expect(accessIdField()).toHaveValue('');
        expect(accessSecretField()).toHaveValue('');
        expect(
            screen.getByText('VACUUM_CLOUD_SETTINGS_ACCESS_SECRET_EMPTY_HELP')
        ).toBeInTheDocument();
        expect(
            screen.getByText('VACUUM_CLOUD_SETTINGS_TEST_NEEDS_SAVED_CREDENTIALS')
        ).toBeInTheDocument();
        expect(testButton()).toBeDisabled();
    });

    it('never shows the stored secret and explains that it is kept', async () => {
        await renderLoadedSection();

        expect(accessIdField()).toHaveValue('abc123');
        expect(accessSecretField()).toHaveValue('');
        expect(accessSecretField()).toHaveAttribute('type', 'password');
        expect(
            screen.getByText('VACUUM_CLOUD_SETTINGS_ACCESS_SECRET_STORED_HELP')
        ).toBeInTheDocument();
        expect(screen.getByText('VACUUM_CLOUD_SETTINGS_REGION_EU')).toBeInTheDocument();
    });

    it('shows the load error with the server message', async () => {
        mockedGetSettings.mockRejectedValue(createServerFailure(500, 'cloud unavailable'));

        renderWithVacuumProviders(<VacuumCloudSettingsSection />);

        expect(await screen.findByText('cloud unavailable')).toBeInTheDocument();
    });

    it('blocks the cloud test while an edit waits to be saved and releases it afterwards', async () => {
        let resolveSave: () => void = () => undefined;
        mockedUpdateSettings.mockReturnValue(
            new Promise((resolve) => {
                resolveSave = () => resolve({ ...storedSettings, access_id: 'abc1234' });
            })
        );
        await renderLoadedSection();
        expect(testButton()).toBeEnabled();

        fireEvent.change(accessIdField(), { target: { value: 'abc1234' } });

        expect(testButton()).toBeDisabled();
        expect(screen.getByText('VACUUM_CLOUD_SETTINGS_TEST_SAVE_FIRST')).toBeInTheDocument();

        fireEvent.blur(accessIdField());
        await waitFor(() => expect(mockedUpdateSettings).toHaveBeenCalledTimes(1));
        expect(testButton()).toBeDisabled();

        mockedGetSettings.mockResolvedValue({ ...storedSettings, access_id: 'abc1234' });
        await act(async () => resolveSave());
        await waitFor(() => expect(testButton()).toBeEnabled());
    });

    it('saves a typed access id once after the debounce with the stored region and an empty secret', async () => {
        mockedUpdateSettings.mockResolvedValue(storedSettings);
        await renderLoadedSection();

        fireEvent.change(accessIdField(), { target: { value: 'abc1234' } });
        expect(mockedUpdateSettings).not.toHaveBeenCalled();

        await waitFor(
            () => expect(mockedUpdateSettings).toHaveBeenCalledTimes(1),
            debouncedSaveTimeoutMs
        );
        expect(mockedUpdateSettings).toHaveBeenCalledWith({
            access_id: 'abc1234',
            access_secret: '',
            region: 'eu',
        });
        expect(await screen.findByText('SETTINGS_SAVE_STATUS_SAVED')).toBeInTheDocument();
    });

    it('saves a region change immediately', async () => {
        mockedUpdateSettings.mockResolvedValue({ ...storedSettings, region: 'us' });
        await renderLoadedSection();

        fireEvent.mouseDown(regionField());
        fireEvent.click(
            await screen.findByRole('option', { name: 'VACUUM_CLOUD_SETTINGS_REGION_US' })
        );

        await waitFor(() => expect(mockedUpdateSettings).toHaveBeenCalledTimes(1));
        expect(mockedUpdateSettings).toHaveBeenCalledWith({
            access_id: 'abc123',
            access_secret: '',
            region: 'us',
        });
    });

    it('sends the typed secret only on blur and clears the field afterwards', async () => {
        mockedUpdateSettings.mockResolvedValue(storedSettings);
        await renderLoadedSection();

        fireEvent.change(accessSecretField(), { target: { value: 's'.repeat(32) } });
        await new Promise((resolve) => setTimeout(resolve, 1000));
        expect(mockedUpdateSettings).not.toHaveBeenCalled();

        fireEvent.blur(accessSecretField());

        await waitFor(() => expect(mockedUpdateSettings).toHaveBeenCalledTimes(1));
        expect(mockedUpdateSettings).toHaveBeenCalledWith({
            access_id: 'abc123',
            access_secret: 's'.repeat(32),
            region: 'eu',
        });
        await waitFor(() => expect(accessSecretField()).toHaveValue(''));
    });

    it('does not send anything when the secret field is blurred empty', async () => {
        await renderLoadedSection();

        fireEvent.change(accessSecretField(), { target: { value: 'x' } });
        fireEvent.change(accessSecretField(), { target: { value: '' } });
        fireEvent.blur(accessSecretField());
        await new Promise((resolve) => setTimeout(resolve, 100));

        expect(mockedUpdateSettings).not.toHaveBeenCalled();
    });

    it('reverts the refused secret and shows the server validation message', async () => {
        mockedUpdateSettings.mockRejectedValue(createServerFailure(400, 'segredo inválido'));
        await renderLoadedSection();

        fireEvent.change(accessSecretField(), { target: { value: 'short' } });
        fireEvent.blur(accessSecretField());

        expect(await screen.findByText('segredo inválido')).toBeInTheDocument();
        expect(accessSecretField()).toHaveValue('');
    });

    it('reverts a refused access id to the stored one', async () => {
        mockedUpdateSettings.mockRejectedValue(createServerFailure(400, 'id inválido'));
        await renderLoadedSection();

        fireEvent.change(accessIdField(), { target: { value: 'bad' } });
        fireEvent.blur(accessIdField());

        expect(await screen.findByText('id inválido')).toBeInTheDocument();
        expect(accessIdField()).toHaveValue('abc123');
    });

    it('reports the cloud test success', async () => {
        mockedTestCloud.mockResolvedValue(undefined);
        await renderLoadedSection();

        fireEvent.click(testButton());

        expect(await screen.findByText('VACUUM_CLOUD_SETTINGS_TEST_SUCCEEDED')).toBeInTheDocument();
    });

    it('reports the cloud test failure with the server message', async () => {
        mockedTestCloud.mockRejectedValue(createServerFailure(502, 'nuvem recusou'));
        await renderLoadedSection();

        fireEvent.click(testButton());

        expect(await screen.findByText('nuvem recusou')).toBeInTheDocument();
    });
});
